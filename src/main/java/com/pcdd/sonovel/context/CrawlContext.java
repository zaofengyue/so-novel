package com.pcdd.sonovel.context;

import cn.hutool.core.date.DateUtil;
import cn.hutool.core.io.FileUtil;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Rule;
import com.pcdd.sonovel.model.Rule.Book;
import com.pcdd.sonovel.utils.FileUtils;
import lombok.Getter;
import okhttp3.OkHttpClient;

import java.io.File;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * 单次抓取/下载任务的显式上下文，替代隐式 ThreadLocal 状态
 */
public class CrawlContext {

    @Getter
    private final AppConfig config;
    @Getter
    private final HttpClientRouter clientRouter;
    private final DownloadProgressListener progressListener;
    private final List<String> failedChapters = Collections.synchronizedList(new ArrayList<>());
    private volatile Book book;
    private volatile File logFile;
    private volatile boolean cancelled;

    public CrawlContext(AppConfig config, HttpClientRouter clientRouter, DownloadProgressListener progressListener) {
        this.config = config;
        this.clientRouter = clientRouter;
        this.progressListener = progressListener;
    }

    public static CrawlContext create(AppConfig config) {
        return new CrawlContext(config, HttpClientRouter.forConfig(config), null);
    }

    public static CrawlContext create(AppConfig config, DownloadProgressListener progressListener) {
        return new CrawlContext(config, HttpClientRouter.forConfig(config), progressListener);
    }

    /**
     * 兼容历史构造器与测试代码（若测试提前设置了 HttpClientContext / BookContext 则复用）
     */
    public static CrawlContext fromLegacy(AppConfig config) {
        OkHttpClient legacyClient = HttpClientContext.get();
        HttpClientRouter router = legacyClient != null
                ? HttpClientRouter.fixed(legacyClient)
                : HttpClientRouter.forConfig(config);
        CrawlContext ctx = new CrawlContext(config, router, null);
        Book legacyBook = BookContext.get();
        if (legacyBook != null) {
            ctx.book = legacyBook;
        }
        return ctx;
    }

    public OkHttpClient getClient(Rule rule) {
        return clientRouter.select(rule);
    }

    public Book getBook() {
        return book;
    }

    public void setBook(Book book) {
        if (book != null) {
            book.setBookName(FileUtils.sanitizeFileName(book.getBookName()));
            book.setAuthor(FileUtils.sanitizeFileName(book.getAuthor()));
        }
        this.book = book;
    }

    public void cancel() {
        this.cancelled = true;
    }

    public boolean isCancelled() {
        return cancelled || Thread.currentThread().isInterrupted();
    }

    public void notifyProgress(long current, int total) {
        if (progressListener != null) {
            progressListener.onProgress(current, total);
        }
    }

    public void recordFailedChapter(String title) {
        String safeTitle = StrUtil.blankToDefault(StrUtil.trim(title), "未知章节");
        failedChapters.add(safeTitle);
    }

    public List<String> getFailedChapters() {
        synchronized (failedChapters) {
            return List.copyOf(failedChapters);
        }
    }

    public File getOrCreateLogFile() {
        if (logFile != null) {
            return logFile;
        }
        synchronized (this) {
            if (logFile == null) {
                Book b = this.book;
                String fileName = b != null
                        ? StrUtil.format("{} ({}) 章节下载 {}.log", b.getBookName(), b.getAuthor(), DateUtil.today())
                        : StrUtil.format("章节下载 {}.log", DateUtil.today());
                logFile = FileUtil.touch("logs", fileName);
            }
            return logFile;
        }
    }

}
