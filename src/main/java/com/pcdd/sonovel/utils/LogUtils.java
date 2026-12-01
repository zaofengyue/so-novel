package com.pcdd.sonovel.utils;

import cn.hutool.cache.Cache;
import cn.hutool.cache.CacheUtil;
import cn.hutool.core.date.DateUtil;
import cn.hutool.core.io.FileUtil;
import cn.hutool.core.lang.Console;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.context.BookContext;
import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.model.LogLevel;
import com.pcdd.sonovel.model.Rule.Book;
import lombok.experimental.UtilityClass;

import java.io.File;

@UtilityClass
public class LogUtils {

    private final Cache<String, File> CACHE_FILE;

    static {
        CACHE_FILE = CacheUtil.newFIFOCache(32);
    }

    public File getLogFile() {
        Book book = BookContext.get();
        String key = StrUtil.format("{} {}", book.getBookName(), book.getAuthor());
        File cached = CACHE_FILE.get(key);
        if (cached != null) {
            return cached;
        }

        String fileName = StrUtil.format("{} ({}) 章节下载 {}.log", book.getBookName(), book.getAuthor(), DateUtil.today());
        File logFile = FileUtil.touch("logs", fileName);
        CACHE_FILE.put(key, logFile);

        return logFile;
    }

    public File getLogFile(CrawlContext context) {
        return context != null ? context.getOrCreateLogFile() : getLogFile();
    }

    private void write(File logFile, LogLevel level, String template, Object... args) {
        String msg = sanitize(StrUtil.format(template, args));
        String logLine = StrUtil.format("[{}] [{}] {}\n", DateUtil.now(), level, msg);
        FileUtil.appendUtf8String(logLine, logFile);
    }

    /**
     * enableProgressbar 决定日志输出方式
     */
    public void logByProgressbar(LogLevel level, int enableProgressbar, String template, Object... args) {
        logByProgressbar(null, level, enableProgressbar, template, args);
    }

    public void logByProgressbar(CrawlContext context, LogLevel level, int enableProgressbar, String template, Object... args) {
        switch (level) {
            case INFO -> {
                if (enableProgressbar == 1) {
                    info(context, template, args);
                } else {
                    infoConsole(context, template, args);
                }
            }
            case WARN -> {
                if (enableProgressbar == 1) {
                    warn(context, template, args);
                } else {
                    warnConsole(context, template, args);
                }
            }
            case ERROR -> {
                if (enableProgressbar == 1) {
                    error(context, template, args);
                } else {
                    errorConsole(context, template, args);
                }
            }
        }
    }

    public void info(String template, Object... args) {
        info((CrawlContext) null, template, args);
    }

    public void info(CrawlContext context, String template, Object... args) {
        write(getLogFile(context), LogLevel.INFO, template, args);
    }

    public void infoConsole(String template, Object... args) {
        infoConsole(null, template, args);
    }

    public void infoConsole(CrawlContext context, String template, Object... args) {
        Console.log("[INFO] " + template, args);
        info(context, template, args);
    }

    public void warn(String template, Object... args) {
        warn((CrawlContext) null, template, args);
    }

    public void warn(CrawlContext context, String template, Object... args) {
        write(getLogFile(context), LogLevel.WARN, template, args);
    }

    public void warnConsole(String template, Object... args) {
        warnConsole(null, template, args);
    }

    public void warnConsole(CrawlContext context, String template, Object... args) {
        Console.log("[WARN] " + template, args);
        warn(context, template, args);
    }

    public void error(String template, Object... args) {
        error((CrawlContext) null, template, args);
    }

    public void error(CrawlContext context, String template, Object... args) {
        write(getLogFile(context), LogLevel.ERROR, template, args);
    }

    public void errorConsole(String template, Object... args) {
        errorConsole(null, template, args);
    }

    public void errorConsole(CrawlContext context, String template, Object... args) {
        Console.error("[ERROR] " + template, args);
        error(context, template, args);
    }

    public void errorConsole(CrawlContext context, Throwable t, String template, Object... args) {
        Console.error(t, "[ERROR] " + template, args);
        error(context, t, template, args);
    }

    public void error(Throwable t, String template, Object... values) {
        error(null, t, template, values);
    }

    public void error(CrawlContext context, Throwable t, String template, Object... values) {
        String msg = sanitize(StrUtil.format(template, values));
        String trace = t == null ? "" : sanitize(getStackTrace(t));
        String logLine = StrUtil.format("[{}] [ERROR] {}\n{}\n",
                DateUtil.now(), msg, trace);
        FileUtil.appendUtf8String(logLine, getLogFile(context));
    }

    public String sanitize(String text) {
        if (StrUtil.isBlank(text)) {
            return text;
        }
        return text
                .replaceAll("(?im)^([^\\r\\n]*?\\b(?:Authorization|Proxy-Authorization|X-Auth-Token|Cookie|Set-Cookie)\\s*:\\s*)[^\\r\\n]+", "$1***")
                .replaceAll("(?i)\\b(w_tsfp|sonovel_token|token|password|passwd|secret|cookie)\\s*([:=])\\s*([^\\s;,&\"'}\\]]+)", "$1$2***");
    }

    private String getStackTrace(Throwable t) {
        StringBuilder sb = new StringBuilder();
        sb.append(t.toString()).append("\n");
        for (StackTraceElement el : t.getStackTrace()) {
            sb.append("\tat ").append(el).append("\n");
        }
        return sb.toString();
    }

}
