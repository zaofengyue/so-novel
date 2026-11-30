package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.collection.CollUtil;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.actions.AggregatedSearchAction;
import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.SearchResult;
import com.pcdd.sonovel.parser.SearchParser;
import com.pcdd.sonovel.web.model.BatchDownloadRequest;
import com.pcdd.sonovel.web.model.DownloadTaskInfo;
import com.pcdd.sonovel.web.service.DownloadTaskManager;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.*;

/**
 * Web 批量搜索并提交下载队列：每行格式为 "书名 作者" 或 "书名"
 */
public class BatchDownloadServlet extends HttpServlet {

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        try {
            BatchDownloadRequest body = RespUtils.readJsonBody(req, BatchDownloadRequest.class);
            if (body == null || CollUtil.isEmpty(body.getLines())) {
                RespUtils.writeError(resp, 400, "请至少输入一行书名信息");
                return;
            }

            Integer sourceId = body.getSourceId();
            List<DownloadTaskInfo> queuedTasks = new ArrayList<>();
            List<String> notFound = new ArrayList<>();

            for (String rawLine : body.getLines()) {
                if (StrUtil.isBlank(rawLine)) {
                    continue;
                }
                String line = rawLine.strip();
                String[] parts = line.split("\\s+", 2);
                String bookName = parts[0];
                String author = parts.length > 1 ? parts[1].strip() : "";

                List<SearchResult> results;
                if (sourceId != null && sourceId > 0) {
                    AppConfig cfg = AppConfigLoader.snapshot();
                    cfg.setSourceId(sourceId);
                    results = new SearchParser(CrawlContext.create(cfg)).parse(bookName);
                } else {
                    results = AggregatedSearchAction.getSearchResults(bookName);
                }

                Optional<SearchResult> matched = results.stream()
                        .filter(sr -> bookName.equals(sr.getBookName())
                                && (StrUtil.isBlank(author) || author.equals(sr.getAuthor())))
                        .findFirst();

                if (matched.isPresent()) {
                    SearchResult sr = matched.get();
                    DownloadTaskInfo task = DownloadTaskManager.submitTask(
                            sr.getUrl(),
                            sr.getBookName(),
                            sr.getAuthor(),
                            body.getFormat(),
                            body.getLanguage(),
                            body.getConcurrency(),
                            null,
                            null
                    );
                    queuedTasks.add(task);
                } else {
                    notFound.add(line);
                }
            }

            Map<String, Object> res = new LinkedHashMap<>();
            res.put("queuedTasks", queuedTasks);
            res.put("notFound", notFound);
            RespUtils.writeJson(resp, res);
        } catch (IllegalArgumentException e) {
            RespUtils.writeError(resp, 400, e.getMessage());
        } catch (Exception e) {
            RespUtils.writeError(resp, 500, "批量下载处理失败: " + e.getMessage());
        }
    }

}
