package com.pcdd.sonovel.web.service;

import cn.hutool.core.date.DateUtil;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.utils.LogUtils;
import lombok.experimental.UtilityClass;

import java.io.BufferedReader;
import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.IOException;
import java.io.OutputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Comparator;
import java.util.Deque;
import java.util.List;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.regex.Pattern;

/**
 * 捕获 WebUI 模式下的控制台标准输出/错误日志，并提供 logs/ 历史日志文件安全读取
 */
@UtilityClass
public class WebLogBuffer {

    private static final int MAX_RUNTIME_LINES = 500;
    private static final int MAX_LINE_CHARS = 2000;
    private static final Pattern ANSI_PATTERN = Pattern.compile("\u001B\\[[0-9;?]*[A-Za-z]");
    private static final AtomicBoolean INSTALLED = new AtomicBoolean(false);
    private static final Deque<String> RUNTIME_LINES = new ArrayDeque<>(MAX_RUNTIME_LINES);
    private static volatile PrintStream origOut;
    private static volatile PrintStream origErr;

    public synchronized void install() {
        if (!INSTALLED.compareAndSet(false, true)) {
            return;
        }
        origOut = System.out;
        origErr = System.err;
        System.setOut(new PrintStream(new TeeLineOutputStream(origOut), true, StandardCharsets.UTF_8));
        System.setErr(new PrintStream(new TeeLineOutputStream(origErr), true, StandardCharsets.UTF_8));
    }

    public synchronized void uninstall() {
        if (!INSTALLED.compareAndSet(true, false)) {
            return;
        }
        if (origOut != null) {
            System.setOut(origOut);
            origOut = null;
        }
        if (origErr != null) {
            System.setErr(origErr);
            origErr = null;
        }
    }

    public List<String> getRuntimeLines(int limit) {
        int safeLimit = clampLimit(limit);
        synchronized (RUNTIME_LINES) {
            int size = RUNTIME_LINES.size();
            int skip = Math.max(0, size - safeLimit);
            List<String> out = new ArrayList<>(Math.min(size, safeLimit));
            int i = 0;
            for (String line : RUNTIME_LINES) {
                if (i++ >= skip) {
                    out.add(line);
                }
            }
            return out;
        }
    }

    public void clearRuntime() {
        synchronized (RUNTIME_LINES) {
            RUNTIME_LINES.clear();
        }
    }

    public List<String> listLogFiles() {
        File logsDir = new File("logs");
        if (!logsDir.exists() || !logsDir.isDirectory()) {
            return List.of();
        }
        File[] files = logsDir.listFiles((dir, name) -> name.endsWith(".log"));
        if (files == null || files.length == 0) {
            return List.of();
        }
        Arrays.sort(files, Comparator.comparingLong(File::lastModified).reversed());
        List<String> names = new ArrayList<>(files.length);
        for (File f : files) {
            names.add(f.getName());
        }
        return names;
    }

    public List<String> readLogFile(String fileName, int limit) {
        if (StrUtil.isBlank(fileName) || fileName.contains("/") || fileName.contains("\\")
                || fileName.contains("..") || !fileName.endsWith(".log")) {
            throw new IllegalArgumentException("非法的日志文件名");
        }
        try {
            Path logsDir = new File("logs").getCanonicalFile().toPath();
            Path target = logsDir.resolve(fileName).normalize();
            if (!target.startsWith(logsDir) || !Files.isRegularFile(target)) {
                throw new IllegalArgumentException("日志文件不存在: " + fileName);
            }
            int safeLimit = clampLimit(limit);
            Deque<String> tail = new ArrayDeque<>(safeLimit);
            try (BufferedReader reader = Files.newBufferedReader(target, StandardCharsets.UTF_8)) {
                String line;
                while ((line = reader.readLine()) != null) {
                    if (tail.size() >= safeLimit) {
                        tail.pollFirst();
                    }
                    tail.addLast(LogUtils.sanitize(line));
                }
            }
            return new ArrayList<>(tail);
        } catch (IllegalArgumentException e) {
            throw e;
        } catch (IOException e) {
            throw new IllegalStateException("读取日志文件失败: " + e.getMessage(), e);
        }
    }

    static void appendRawLine(String rawLine) {
        if (rawLine == null) {
            return;
        }
        String text = rawLine;
        while (text.endsWith("\r")) {
            text = text.substring(0, text.length() - 1);
        }
        int lastCr = text.lastIndexOf('\r');
        if (lastCr >= 0) {
            text = text.substring(lastCr + 1);
        }
        text = ANSI_PATTERN.matcher(text).replaceAll("");
        if (StrUtil.isBlank(text)) {
            return;
        }
        // 过滤进度条刷屏帧
        if (text.startsWith("Downloading...") && text.contains("%")) {
            return;
        }
        String sanitized = LogUtils.sanitize(text);
        if (sanitized.length() > MAX_LINE_CHARS) {
            sanitized = sanitized.substring(0, MAX_LINE_CHARS) + " ...";
        }
        String entry = "[" + DateUtil.formatTime(DateUtil.date()) + "] " + sanitized;
        synchronized (RUNTIME_LINES) {
            if (RUNTIME_LINES.size() >= MAX_RUNTIME_LINES) {
                RUNTIME_LINES.pollFirst();
            }
            RUNTIME_LINES.addLast(entry);
        }
    }

    private int clampLimit(int limit) {
        if (limit <= 0) {
            return 300;
        }
        return Math.min(limit, 2000);
    }

    private static final class TeeLineOutputStream extends OutputStream {

        private final PrintStream delegate;
        private final ByteArrayOutputStream buffer = new ByteArrayOutputStream(256);

        private TeeLineOutputStream(PrintStream delegate) {
            this.delegate = delegate;
        }

        @Override
        public synchronized void write(int b) {
            delegate.write(b);
            if (b == '\n') {
                flushBuffer();
            } else {
                buffer.write(b);
            }
        }

        @Override
        public synchronized void write(byte[] b, int off, int len) {
            delegate.write(b, off, len);
            int segmentStart = off;
            int end = off + len;
            for (int i = off; i < end; i++) {
                if (b[i] == '\n') {
                    if (i > segmentStart) {
                        buffer.write(b, segmentStart, i - segmentStart);
                    }
                    flushBuffer();
                    segmentStart = i + 1;
                }
            }
            if (segmentStart < end) {
                buffer.write(b, segmentStart, end - segmentStart);
            }
        }

        @Override
        public synchronized void flush() {
            delegate.flush();
        }

        private void flushBuffer() {
            if (buffer.size() > 0) {
                String line = buffer.toString(StandardCharsets.UTF_8);
                buffer.reset();
                appendRawLine(line);
            }
        }
    }

}
