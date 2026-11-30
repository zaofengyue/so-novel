package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.handler.SearchResultsHandler;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.SearchResult;
import com.pcdd.sonovel.parser.SearchParser;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.List;

/**
 * 指定单个书源进行搜索
 */
public class SingleSearchServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        String sourceIdStr = req.getParameter("sourceId");
        String kw = req.getParameter("kw");
        if (StrUtil.isBlank(sourceIdStr) || StrUtil.isBlank(kw)) {
            RespUtils.writeError(resp, 400, "sourceId 与搜索关键词均不能为空");
            return;
        }
        try {
            int sourceId = Integer.parseInt(sourceIdStr.strip());
            AppConfig cfg = AppConfigLoader.snapshot();
            cfg.setSourceId(sourceId);
            CrawlContext ctx = CrawlContext.create(cfg);
            List<SearchResult> results = new SearchParser(ctx).parse(kw.strip());
            List<SearchResult> sorted = SearchResultsHandler.filterAndSort(results, kw.strip(), cfg);

            String limitStr = req.getParameter("searchLimit");
            if (StrUtil.isNotBlank(limitStr)) {
                int limit = Integer.parseInt(limitStr.strip());
                if (limit > 0 && limit < sorted.size()) {
                    sorted = sorted.subList(0, limit);
                }
            }
            RespUtils.writeJson(resp, sorted);
        } catch (IllegalArgumentException e) {
            RespUtils.writeError(resp, 400, e.getMessage());
        } catch (Exception e) {
            RespUtils.writeError(resp, 500, "单源搜索失败: " + e.getMessage());
        }
    }

}
