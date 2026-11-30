package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.web.model.DownloadTaskInfo;
import com.pcdd.sonovel.web.service.DownloadTaskManager;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

public class BookFetchServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        handleRequest(req, resp);
    }

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        handleRequest(req, resp);
    }

    private void handleRequest(HttpServletRequest req, HttpServletResponse resp) {
        try {
            String bookUrl = req.getParameter("url");
            String bookName = req.getParameter("bookName");
            String author = req.getParameter("author");
            String format = req.getParameter("format");
            String language = req.getParameter("language");
            Integer concurrency = parseIntOrNull(req.getParameter("concurrency"), "并发数必须为整数");
            Integer startChapter = parseIntOrNull(req.getParameter("startChapter"), "起始章节必须为整数");
            Integer endChapter = parseIntOrNull(req.getParameter("endChapter"), "结束章节必须为整数");

            DownloadTaskInfo task = DownloadTaskManager.submitTask(
                    bookUrl, bookName, author, format, language, concurrency, startChapter, endChapter
            );
            RespUtils.writeJson(resp, task);
        } catch (IllegalArgumentException e) {
            RespUtils.writeError(resp, 400, e.getMessage());
        } catch (Exception e) {
            RespUtils.writeError(resp, 500, e.getMessage());
        }
    }

    private Integer parseIntOrNull(String value, String errMsg) {
        if (StrUtil.isBlank(value)) {
            return null;
        }
        try {
            return Integer.parseInt(value.strip());
        } catch (NumberFormatException e) {
            throw new IllegalArgumentException(errMsg);
        }
    }

}
