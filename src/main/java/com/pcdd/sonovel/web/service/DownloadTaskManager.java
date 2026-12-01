package com.pcdd.sonovel.web.service;

import cn.hutool.core.lang.Console;
import cn.hutool.core.util.IdUtil;
import cn.hutool.core.util.NumberUtil;
import cn.hutool.core.util.StrUtil;
import cn.hutool.json.JSONUtil;
import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.core.Crawler;
import com.pcdd.sonovel.core.HtmlExtractor;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Rule;
import com.pcdd.sonovel.model.Rule.Book;
import com.pcdd.sonovel.utils.SourceUtils;
import com.pcdd.sonovel.web.model.DownloadTaskInfo;
import com.pcdd.sonovel.web.model.DownloadTaskStatus;
import com.pcdd.sonovel.web.servlet.DownloadProgressSseServlet;
import lombok.experimental.UtilityClass;

import java.util.*;
import java.util.concurrent.*;

/**
 * Web 后台下载任务队列与状态管理器
 */
@UtilityClass
public class DownloadTaskManager {

    private static final Set<String> ALLOWED_FORMATS = Set.of("epub", "txt", "html", "pdf");
    private static final Set<String> ALLOWED_LANGUAGES = Set.of("zh-cn", "zh-tw", "zh-hant");

    private static final ExecutorService TASK_EXECUTOR = Executors.newFixedThreadPool(3);
    private static final Map<String, TaskEntry> TASKS = new ConcurrentHashMap<>();

    private static class TaskEntry {
        final DownloadTaskInfo info;
        final CrawlContext context;
        volatile Future<?> future;

        TaskEntry(DownloadTaskInfo info, CrawlContext context) {
            this.info = info;
            this.context = context;
        }
    }

    public DownloadTaskInfo submitTask(String url,
                                       String bookName,
                                       String author,
                                       String format,
                                       String language,
                                       Integer concurrency,
                                       Integer startChapter,
                                       Integer endChapter) {
        if (StrUtil.isBlank(url)) {
            throw new IllegalArgumentException("书籍链接不能为空");
        }
        String trimmedUrl = url.strip();
        Rule rule = SourceUtils.getRule(trimmedUrl);
        if (rule.isDisabled()) {
            throw new IllegalArgumentException(StrUtil.format("书源 {} ({}) 已被禁用", rule.getId(), rule.getName()));
        }
        if (rule.getBook() != null && StrUtil.isNotBlank(rule.getBook().getUrl())) {
            trimmedUrl = HtmlExtractor.executeDsl(rule.getBook().getUrl(), trimmedUrl);
        }

        if (StrUtil.isNotBlank(format) && !ALLOWED_FORMATS.contains(format.toLowerCase())) {
            throw new IllegalArgumentException("不支持的下载格式: " + format + "，可选: epub, txt, html, pdf");
        }
        if (StrUtil.isNotBlank(language) && !ALLOWED_LANGUAGES.contains(language.toLowerCase())) {
            throw new IllegalArgumentException("不支持的语言: " + language + "，可选: zh-CN, zh-TW, zh-Hant");
        }

        AppConfig cfg = AppConfigLoader.snapshot();
        cfg.setSourceId(rule.getId());
        if (StrUtil.isNotBlank(format)) {
            cfg.setExtName(format.toLowerCase());
        }
        if (StrUtil.isNotBlank(language)) {
            cfg.setLanguage(language);
        }
        if (concurrency != null) {
            int configConcurrency = cfg.getConcurrency() != null ? cfg.getConcurrency() : -1;
            int maxAllowed = configConcurrency > 0 ? configConcurrency : 100;
            if (concurrency < 1 || concurrency > maxAllowed) {
                throw new IllegalArgumentException("并发数须在 1~" + maxAllowed + " 之间");
            }
            cfg.setConcurrency(concurrency);
        }
        if (startChapter != null && startChapter < 1) {
            throw new IllegalArgumentException("起始章节必须大于等于 1");
        }
        if (startChapter != null && endChapter != null && startChapter > endChapter) {
            throw new IllegalArgumentException("起始章节不能大于结束章节");
        }

        String taskId = IdUtil.fastSimpleUUID();
        long now = System.currentTimeMillis();
        DownloadTaskInfo info = DownloadTaskInfo.builder()
                .taskId(taskId)
                .url(trimmedUrl)
                .sourceId(rule.getId())
                .sourceName(rule.getName())
                .bookName(StrUtil.blankToDefault(bookName, trimmedUrl))
                .author(StrUtil.nullToEmpty(author))
                .format(cfg.getExtName())
                .startChapter(startChapter)
                .endChapter(endChapter)
                .status(DownloadTaskStatus.QUEUED)
                .completed(0)
                .total(0)
                .message("排队中...")
                .createdAt(now)
                .updatedAt(now)
                .build();

        CrawlContext ctx = CrawlContext.create(cfg, (current, total) -> updateProgress(taskId, current, total));
        TaskEntry entry = new TaskEntry(info, ctx);
        TASKS.put(taskId, entry);
        broadcastTaskUpdate(info);

        String targetUrl = trimmedUrl;
        entry.future = TASK_EXECUTOR.submit(() -> runTask(entry, targetUrl, startChapter, endChapter));
        return copyInfo(info);
    }

    private void runTask(TaskEntry entry, String targetUrl, Integer startChapter, Integer endChapter) {
        DownloadTaskInfo info = entry.info;
        if (entry.context.isCancelled()) {
            markCancelled(info, "已取消");
            return;
        }

        synchronized (info) {
            info.setStatus(DownloadTaskStatus.RUNNING);
            info.setMessage("正在解析目录与书籍信息...");
            info.setUpdatedAt(System.currentTimeMillis());
        }
        broadcastTaskUpdate(info);

        try {
            double elapsed = new Crawler(entry.context).crawl(targetUrl, startChapter, endChapter);
            Book book = entry.context.getBook();
            List<String> failedChapters = entry.context.getFailedChapters();
            String doneMsg;
            if (failedChapters.isEmpty()) {
                doneMsg = "下载完成";
            } else {
                String preview = String.join("、", failedChapters.subList(0, Math.min(3, failedChapters.size())));
                String suffix = failedChapters.size() > 3 ? " 等" : "";
                doneMsg = StrUtil.format("下载完成（共 {} 章失败：{}{}，详见日志）", failedChapters.size(), preview, suffix);
            }
            synchronized (info) {
                if (book != null) {
                    info.setBookName(book.getBookName());
                    info.setAuthor(book.getAuthor());
                }
                info.setStatus(DownloadTaskStatus.COMPLETED);
                info.setFailedCount(failedChapters.size());
                info.setFailedChapters(failedChapters.size() > 20
                        ? List.copyOf(failedChapters.subList(0, 20))
                        : failedChapters);
                info.setElapsedSeconds(NumberUtil.round(elapsed, 2).doubleValue());
                info.setMessage(doneMsg);
                info.setUpdatedAt(System.currentTimeMillis());
            }
            broadcastTaskUpdate(info);
        } catch (Throwable t) {
            Console.error(t, "Web 下载任务异常: {}", info.getBookName());
            if (entry.context.isCancelled()) {
                markCancelled(info, "任务已取消");
            } else {
                synchronized (info) {
                    info.setStatus(DownloadTaskStatus.FAILED);
                    info.setMessage(StrUtil.blankToDefault(t.getMessage(), t.getClass().getSimpleName()));
                    info.setUpdatedAt(System.currentTimeMillis());
                }
                broadcastTaskUpdate(info);
            }
        }
    }

    private void updateProgress(String taskId, long current, int total) {
        TaskEntry entry = TASKS.get(taskId);
        if (entry == null) {
            return;
        }
        DownloadTaskInfo info = entry.info;
        Book book = entry.context.getBook();
        synchronized (info) {
            if (book != null) {
                info.setBookName(book.getBookName());
                info.setAuthor(book.getAuthor());
            }
            info.setCompleted(current);
            info.setTotal(total);
            if (info.getStatus() == DownloadTaskStatus.RUNNING) {
                info.setMessage(current >= total && total > 0 ? "正在打包生成电子书..." : "正在下载章节...");
            }
            info.setUpdatedAt(System.currentTimeMillis());
        }
        broadcastTaskUpdate(info);
    }

    private void markCancelled(DownloadTaskInfo info, String msg) {
        synchronized (info) {
            info.setStatus(DownloadTaskStatus.CANCELLED);
            info.setMessage(msg);
            info.setUpdatedAt(System.currentTimeMillis());
        }
        broadcastTaskUpdate(info);
    }

    public boolean cancelTask(String taskId) {
        TaskEntry entry = TASKS.get(taskId);
        if (entry == null) {
            return false;
        }
        DownloadTaskStatus status = entry.info.getStatus();
        if (status == DownloadTaskStatus.COMPLETED || status == DownloadTaskStatus.FAILED || status == DownloadTaskStatus.CANCELLED) {
            return false;
        }
        entry.context.cancel();
        if (status == DownloadTaskStatus.QUEUED && entry.future != null) {
            entry.future.cancel(true);
            markCancelled(entry.info, "已取消排队");
        } else {
            synchronized (entry.info) {
                entry.info.setMessage("正在取消...");
                entry.info.setUpdatedAt(System.currentTimeMillis());
            }
            broadcastTaskUpdate(entry.info);
        }
        return true;
    }

    public int clearFinishedTasks() {
        int removed = 0;
        Iterator<Map.Entry<String, TaskEntry>> it = TASKS.entrySet().iterator();
        while (it.hasNext()) {
            DownloadTaskStatus status = it.next().getValue().info.getStatus();
            if (status == DownloadTaskStatus.COMPLETED || status == DownloadTaskStatus.FAILED || status == DownloadTaskStatus.CANCELLED) {
                it.remove();
                removed++;
            }
        }
        broadcastSnapshot();
        return removed;
    }

    public List<DownloadTaskInfo> listTasks() {
        List<DownloadTaskInfo> list = new ArrayList<>();
        for (TaskEntry entry : TASKS.values()) {
            list.add(copyInfo(entry.info));
        }
        list.sort(Comparator.comparingLong(DownloadTaskInfo::getCreatedAt).reversed());
        return list;
    }

    private DownloadTaskInfo copyInfo(DownloadTaskInfo src) {
        synchronized (src) {
            return DownloadTaskInfo.builder()
                    .taskId(src.getTaskId())
                    .url(src.getUrl())
                    .sourceId(src.getSourceId())
                    .sourceName(src.getSourceName())
                    .bookName(src.getBookName())
                    .author(src.getAuthor())
                    .format(src.getFormat())
                    .startChapter(src.getStartChapter())
                    .endChapter(src.getEndChapter())
                    .status(src.getStatus())
                    .completed(src.getCompleted())
                    .total(src.getTotal())
                    .message(src.getMessage())
                    .elapsedSeconds(src.getElapsedSeconds())
                    .createdAt(src.getCreatedAt())
                    .updatedAt(src.getUpdatedAt())
                    .build();
        }
    }

    private void broadcastTaskUpdate(DownloadTaskInfo info) {
        String payload = JSONUtil.toJsonStr(Map.of(
                "type", "task-update",
                "task", copyInfo(info)
        ));
        DownloadProgressSseServlet.sendProgress(payload);
    }

    private void broadcastSnapshot() {
        String payload = JSONUtil.toJsonStr(Map.of(
                "type", "task-snapshot",
                "tasks", listTasks()
        ));
        DownloadProgressSseServlet.sendProgress(payload);
    }

}
