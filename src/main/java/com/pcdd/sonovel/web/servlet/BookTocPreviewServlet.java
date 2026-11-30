package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.core.HtmlExtractor;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Chapter;
import com.pcdd.sonovel.model.Rule;
import com.pcdd.sonovel.model.Rule.Book;
import com.pcdd.sonovel.parser.BookParser;
import com.pcdd.sonovel.parser.TocParser;
import com.pcdd.sonovel.utils.SourceUtils;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * 预览书籍详情与章节目录总数（用于 URL 直链下载及章节范围选择）
 */
public class BookTocPreviewServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        String url = req.getParameter("url");
        if (StrUtil.isBlank(url)) {
            RespUtils.writeError(resp, 400, "书籍链接不能为空");
            return;
        }
        try {
            String targetUrl = url.strip();
            Rule rule = SourceUtils.getRule(targetUrl);
            if (rule.getBook() != null && StrUtil.isNotBlank(rule.getBook().getUrl())) {
                targetUrl = HtmlExtractor.executeDsl(rule.getBook().getUrl(), targetUrl);
            }

            AppConfig cfg = AppConfigLoader.snapshot();
            cfg.setSourceId(rule.getId());
            CrawlContext ctx = CrawlContext.create(cfg);

            Book book = new BookParser(ctx).parse(targetUrl);
            List<Chapter> toc = new TocParser(ctx).parseAll(targetUrl);

            Map<String, Object> result = new LinkedHashMap<>();
            result.put("url", targetUrl);
            result.put("sourceId", rule.getId());
            result.put("sourceName", rule.getName());
            result.put("bookName", book.getBookName());
            result.put("author", book.getAuthor());
            result.put("latestChapter", book.getLatestChapter());
            result.put("chapterCount", toc.size());
            result.put("firstChapter", toc.isEmpty() ? "" : toc.getFirst().getTitle());
            result.put("lastChapter", toc.isEmpty() ? "" : toc.getLast().getTitle());
            RespUtils.writeJson(resp, result);
        } catch (IllegalArgumentException e) {
            RespUtils.writeError(resp, 400, e.getMessage());
        } catch (Exception e) {
            RespUtils.writeError(resp, 500, "解析书籍信息失败: " + e.getMessage());
        }
    }

}
