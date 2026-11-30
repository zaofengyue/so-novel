package com.pcdd.sonovel.web.servlet;

import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.utils.SourceUtils;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.Map;

public class SourceListServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        String uri = req.getRequestURI();
        if (uri.endsWith("/check")) {
            RespUtils.writeJson(resp, SourceUtils.getActivatedSourcesWithAvailabilityCheck());
        } else if (uri.endsWith("/files")) {
            RespUtils.writeJson(resp, Map.of(
                    "activeRules", AppConfigLoader.APP_CONFIG.getActiveRules(),
                    "files", SourceUtils.listRuleFiles()
            ));
        } else {
            RespUtils.writeJson(resp, SourceUtils.getActivatedSources());
        }
    }

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        if (req.getRequestURI().endsWith("/reload")) {
            SourceUtils.reloadRules();
            RespUtils.writeJson(resp, SourceUtils.getActivatedSources());
        } else {
            RespUtils.writeError(resp, 405, "不支持的请求方法");
        }
    }

}
