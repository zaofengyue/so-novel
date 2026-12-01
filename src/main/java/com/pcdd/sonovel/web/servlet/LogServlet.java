package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.web.service.WebLogBuffer;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.List;
import java.util.Map;

public class LogServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        String source = StrUtil.blankToDefault(req.getParameter("source"), "runtime");
        int limit = parseLimit(req.getParameter("limit"));
        List<String> files = WebLogBuffer.listLogFiles();
        try {
            List<String> lines = "runtime".equals(source)
                    ? WebLogBuffer.getRuntimeLines(limit)
                    : WebLogBuffer.readLogFile(source, limit);
            RespUtils.writeJson(resp, Map.of(
                    "source", source,
                    "files", files,
                    "lines", lines,
                    "total", lines.size()
            ));
        } catch (IllegalArgumentException e) {
            RespUtils.writeError(resp, 400, e.getMessage());
        } catch (Exception e) {
            RespUtils.writeError(resp, 500, "读取日志失败: " + e.getMessage());
        }
    }

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        if (req.getRequestURI().endsWith("/clear")) {
            WebLogBuffer.clearRuntime();
            RespUtils.writeJson(resp, Map.of("cleared", true));
        } else {
            RespUtils.writeError(resp, 405, "不支持的请求方法");
        }
    }

    private int parseLimit(String val) {
        if (StrUtil.isBlank(val)) {
            return 300;
        }
        try {
            return Integer.parseInt(val.trim());
        } catch (NumberFormatException e) {
            return 300;
        }
    }

}
