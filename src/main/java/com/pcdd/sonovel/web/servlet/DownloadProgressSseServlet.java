package com.pcdd.sonovel.web.servlet;

import cn.hutool.json.JSONUtil;
import com.pcdd.sonovel.web.service.DownloadTaskManager;
import jakarta.servlet.*;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;

public class DownloadProgressSseServlet extends HttpServlet {

    private static final Set<AsyncContext> clients = ConcurrentHashMap.newKeySet();

    public static void sendProgress(String json) {
        byte[] bytes = ("data: " + json + "\n\n").getBytes(StandardCharsets.UTF_8);

        for (AsyncContext ctx : clients) {
            try {
                // 使用 synchronized 确保单 client 消息顺序并处理连接状态
                synchronized (ctx) {
                    ServletResponse resp = ctx.getResponse();
                    if (resp != null) {
                        ServletOutputStream out = resp.getOutputStream();
                        out.write(bytes);
                        out.flush();
                    } else {
                        clients.remove(ctx);
                    }
                }
            } catch (Exception e) {
                clients.remove(ctx);
                try {
                    ctx.complete();
                } catch (Exception ignored) {
                }
            }
        }
    }

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) throws IOException {
        resp.setStatus(HttpServletResponse.SC_OK);
        resp.setContentType("text/event-stream;charset=UTF-8");
        resp.setHeader("Cache-Control", "no-cache");
        resp.setHeader("Connection", "keep-alive");
        resp.setHeader("X-Accel-Buffering", "no");

        AsyncContext asyncContext = req.startAsync();
        asyncContext.setTimeout(0);

        asyncContext.addListener(new AsyncListener() {
            @Override
            public void onComplete(AsyncEvent event) {
                clients.remove(asyncContext);
            }

            @Override
            public void onError(AsyncEvent event) {
                clients.remove(asyncContext);
            }

            @Override
            public void onStartAsync(AsyncEvent event) {
            }

            @Override
            public void onTimeout(AsyncEvent event) {
                clients.remove(asyncContext);
                event.getAsyncContext().complete();
            }
        });

        ServletOutputStream out = resp.getOutputStream();
        clients.add(asyncContext);

        out.write("retry: 10000\n".getBytes(StandardCharsets.UTF_8));
        String snapshotJson = JSONUtil.toJsonStr(Map.of(
                "type", "task-snapshot",
                "tasks", DownloadTaskManager.listTasks()
        ));
        out.write(("data: " + snapshotJson + "\n\n").getBytes(StandardCharsets.UTF_8));
        out.flush();
    }

}
