package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.web.service.DownloadTaskManager;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.Map;

public class DownloadTaskServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        handle(req, resp);
    }

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        handle(req, resp);
    }

    private void handle(HttpServletRequest req, HttpServletResponse resp) {
        String uri = req.getRequestURI();
        if (uri.endsWith("/cancel")) {
            String taskId = req.getParameter("taskId");
            if (StrUtil.isBlank(taskId)) {
                RespUtils.writeError(resp, 400, "taskId 不能为空");
                return;
            }
            boolean ok = DownloadTaskManager.cancelTask(taskId);
            RespUtils.writeJson(resp, Map.of("cancelled", ok));
        } else if (uri.endsWith("/clear")) {
            int count = DownloadTaskManager.clearFinishedTasks();
            RespUtils.writeJson(resp, Map.of("cleared", count));
        } else {
            RespUtils.writeJson(resp, DownloadTaskManager.listTasks());
        }
    }

}
