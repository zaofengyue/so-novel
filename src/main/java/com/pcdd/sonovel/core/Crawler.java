package com.pcdd.sonovel.core;

import cn.hutool.core.collection.CollUtil;
import cn.hutool.core.date.StopWatch;
import cn.hutool.core.io.FileUtil;
import cn.hutool.core.lang.Console;
import cn.hutool.core.util.NumberUtil;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.exception.CrawlAbortedException;
import com.pcdd.sonovel.handler.CrawlerPostHandler;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Chapter;
import com.pcdd.sonovel.model.Rule.Book;
import com.pcdd.sonovel.parser.BookParser;
import com.pcdd.sonovel.parser.ChapterParser;
import com.pcdd.sonovel.parser.TocParser;
import com.pcdd.sonovel.utils.FileUtils;
import com.pcdd.sonovel.utils.LogUtils;
import com.pcdd.sonovel.utils.VirtualThreadLimiter;
import lombok.SneakyThrows;
import me.tongfei.progressbar.ProgressBar;

import java.io.BufferedOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

import static org.fusesource.jansi.AnsiRenderer.render;

/**
 * @author pcdd
 * Created at 2021/6/10
 */
public class Crawler {

    private final CrawlContext context;
    private final AppConfig config;
    private int digitCount;
    private String bookDir;

    public Crawler(CrawlContext context) {
        this.context = context;
        this.config = context.getConfig();
    }

    public Crawler(AppConfig config) {
        this(CrawlContext.fromLegacy(config));
    }

    public double crawl(String bookUrl) {
        return crawl(bookUrl, null, null);
    }

    public double crawl(String bookUrl, Integer startChapter, Integer endChapter) {
        TocParser tocParser = new TocParser(context);
        List<Chapter> toc = tocParser.parseAll(bookUrl);
        // 大概率是部分书源的目录页有反爬导致
        if (CollUtil.isEmpty(toc)) {
            Console.error("<== 源站章节目录为空，中止下载");
            throw new CrawlAbortedException("源站章节目录为空，中止下载");
        }
        int totalChapters = toc.size();
        if (startChapter != null || endChapter != null) {
            int start = startChapter != null ? Math.max(1, startChapter) : 1;
            int end = endChapter != null ? Math.min(totalChapters, endChapter) : totalChapters;
            if (start > end || start > totalChapters) {
                throw new CrawlAbortedException(StrUtil.format("章节范围无效: {}~{}，本书共 {} 章", start, end, totalChapters));
            }
            toc = CollUtil.sub(toc, start - 1, end);
            Console.log("<== 共计 {} 章，本次选取第 {}~{} 章（共 {} 章）", totalChapters, start, end, toc.size());
        } else {
            Console.log("<== 共计 {} 章", toc.size());
        }
        return crawl(bookUrl, toc);
    }

    /**
     * 爬取小说
     *
     * @param bookUrl 详情页链接
     * @param toc     章节目录
     * @return 总耗时
     */
    @SneakyThrows
    public double crawl(String bookUrl, List<Chapter> toc) {
        if (CollUtil.isEmpty(toc)) {
            throw new CrawlAbortedException("章节列表为空，中止下载");
        }

        digitCount = String.valueOf(toc.size()).length();
        Book book = new BookParser(context).parse(bookUrl);
        context.setBook(book);

        // 下载临时目录名格式：书名 (作者) EXT
        bookDir = FileUtils.sanitizeFileName(
                "%s (%s) %s".formatted(book.getBookName(), book.getAuthor(), config.getExtName().toUpperCase()));
        File dir = FileUtil.mkdir(new File(config.getDownloadPath() + File.separator + bookDir));
        if (!dir.exists()) {
            String msg = """
                    创建下载目录失败：%s
                    1. 检查 config.ini 下载路径是否合法
                    2. 尝试以管理员身份运行（部分目录需要管理员权限）
                    """.formatted(dir);
            Console.log(render(msg, "red"));
            throw new CrawlAbortedException("创建下载目录失败: " + dir.getAbsolutePath());
        }

        // 并发数最大值为 100
        if (config.getConcurrency() > 100) {
            config.setConcurrency(100);
        }

        // IO 密集型任务，不要和 CPU 核数绑定
        int maxConcurrent = config.getConcurrency() == -1
                ? Math.min(50, toc.size())
                : Math.min(config.getConcurrency(), toc.size());

        LogUtils.infoConsole(context, "开始下载:《{}》({}) 共计 {} 章 | 最大并发 {}",
                book.getBookName(), book.getAuthor(), toc.size(), maxConcurrent);

        StopWatch stopWatch = new StopWatch();
        stopWatch.start();
        ChapterParser chapterParser = new ChapterParser(context);
        ProgressBar progressBar = null;

        if (config.getEnableProgressbar() == 1) {
            try {
                progressBar = ProgressBar.builder()
                        .setTaskName("Downloading...")
                        .setInitialMax(toc.size())
                        .setMaxRenderedLength(100)
                        .setUpdateIntervalMillis(100)
                        .showSpeed()
                        .build();
            } catch (Exception e) {
                Console.error("下载进度条初始化失败，已切换为静默下载");
            }
        }

        ProgressBar finalProgressBar = progressBar;
        AtomicInteger completed = new AtomicInteger(0);
        AtomicReference<CrawlAbortedException> abortedError = new AtomicReference<>();
        int notifyStep = Math.max(1, Math.min(20, toc.size() / 20));
        context.notifyProgress(0, toc.size());

        try {
            // IO 密集任务，瓶颈在网络和磁盘而不是 CPU
            try (var limiter = new VirtualThreadLimiter(maxConcurrent)) {
                for (Chapter item : toc) {
                    if (context.isCancelled() || abortedError.get() != null) {
                        break;
                    }
                    limiter.submit(() -> {
                        if (context.isCancelled() || abortedError.get() != null) {
                            return;
                        }
                        try {
                            Chapter parsed = chapterParser.parse(item);
                            if (parsed == null || !createChapterFile(parsed)) {
                                context.recordFailedChapter(item.getTitle());
                            }
                        } catch (CrawlAbortedException e) {
                            abortedError.compareAndSet(null, e);
                        } catch (Throwable t) {
                            LogUtils.error(context, t, "❌ 章节下载异常: 【{}】({})", item.getTitle(), item.getUrl());
                            context.recordFailedChapter(item.getTitle());
                        } finally {
                            if (!context.isCancelled()) {
                                long currentIndex = completed.incrementAndGet();
                                if (finalProgressBar != null) {
                                    finalProgressBar.stepTo(currentIndex);
                                }
                                if (currentIndex % notifyStep == 0 || currentIndex == toc.size()) {
                                    context.notifyProgress(currentIndex, toc.size());
                                }
                            }
                        }
                    });
                }
            }
        } finally {
            if (progressBar != null) {
                progressBar.close();
            }
        }

        if (context.isCancelled()) {
            FileUtil.del(dir);
            throw new CrawlAbortedException("下载任务已取消");
        }
        if (abortedError.get() != null) {
            throw abortedError.get();
        }

        LogUtils.info(context, "-".repeat(100));
        Console.log("<== 章节下载日志已保存至 {}，请检查是否有 [ERROR] 级别的日志。",
                LogUtils.getLogFile(context).getAbsolutePath());

        new CrawlerPostHandler(config).handle(book, dir);
        stopWatch.stop();

        List<String> failedChapters = context.getFailedChapters();
        if (!failedChapters.isEmpty()) {
            String preview = String.join("、", failedChapters.subList(0, Math.min(5, failedChapters.size())));
            String suffix = failedChapters.size() > 5 ? " 等" : "";
            Console.log(render("<== ⚠️ 共 {} 章抓取失败（已跳过）：{}{}\n", "yellow"),
                    failedChapters.size(), preview, suffix);
            LogUtils.warn(context, "共 {} 章抓取失败（已跳过）：{}{}", failedChapters.size(), preview, suffix);
        }

        double totalTimeSeconds = stopWatch.getTotalTimeSeconds();
        Console.log(render("<== 完成！总耗时 {} s\n", "green"), NumberUtil.round(totalTimeSeconds, 2));
        return totalTimeSeconds;
    }

    /**
     * 保存章节
     */
    private boolean createChapterFile(Chapter chapter) {
        if (chapter == null) {
            return false;
        }

        try (OutputStream fos = new BufferedOutputStream(new FileOutputStream(generateChapterPath(chapter)))) {
            fos.write(chapter.getContent().getBytes(StandardCharsets.UTF_8));
            return true;
        } catch (Exception e) {
            LogUtils.error(context, e, "❌ 写入章节文件失败: 【{}】", chapter.getTitle());
            return false;
        }
    }

    private String generateChapterPath(Chapter chapter) {
        String parentPath = config.getDownloadPath() + File.separator + bookDir + File.separator;
        // 文件名下划线前的数字前补零
        String order = digitCount >= String.valueOf(chapter.getOrder()).length()
                ? StrUtil.padPre(chapter.getOrder() + "", digitCount, '0') // 全本下载
                : String.valueOf(chapter.getOrder()); // 非全本下载

        return parentPath + order + switch (config.getExtName()) {
            // 下划线用于兼容，不要删除，见 com/pcdd/sonovel/handler/HtmlTocHandler.java:28
            case "html" -> "_.html";
            case "txt" -> "_" + FileUtils.sanitizeFileName(chapter.getTitle()) + ".txt";
            // 转换前的格式为 html
            case "epub", "pdf" -> "_" + FileUtils.sanitizeFileName(chapter.getTitle()) + ".html";
            default -> throw new IllegalStateException("暂不支持的下载格式: " + config.getExtName());
        };
    }

}
