package com.pcdd.sonovel.web;

import cn.hutool.core.lang.Console;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.web.filter.WebAuthFilter;
import com.pcdd.sonovel.web.servlet.*;
import jakarta.servlet.DispatcherType;
import org.eclipse.jetty.ee11.servlet.DefaultServlet;
import org.eclipse.jetty.ee11.servlet.FilterHolder;
import org.eclipse.jetty.ee11.servlet.ServletContextHandler;
import org.eclipse.jetty.ee11.servlet.ServletHolder;
import org.eclipse.jetty.server.Server;
import org.eclipse.jetty.server.ServerConnector;
import org.eclipse.jetty.util.Jetty;
import org.eclipse.jetty.util.resource.ResourceFactory;

import java.util.EnumSet;

import static org.fusesource.jansi.AnsiRenderer.render;

public class WebServer {

    public void start() {
        String host = AppConfigLoader.APP_CONFIG.getWebHost();
        int port = AppConfigLoader.APP_CONFIG.getWebPort();
        Server server = new Server();
        ServerConnector connector = new ServerConnector(server);
        if (StrUtil.isNotBlank(host)) {
            connector.setHost(host);
        }
        connector.setPort(port);
        server.addConnector(connector);

        ServletContextHandler context = createServletContext();
        registerServlets(context);
        server.setHandler(context);
        try {
            server.start();
            Console.log("SoNovel {}", "v" + AppConfigLoader.APP_CONFIG.getVersion());
            Console.log(render("✔ Web server started (Jetty {})", "green"), Jetty.VERSION);
            String displayHost = (StrUtil.isBlank(host) || "0.0.0.0".equals(host)) ? "localhost" : host;
            Console.log(render("➜ Local: http://{}:{}/", "blue"), displayHost, port);
            if (StrUtil.isNotBlank(AppConfigLoader.APP_CONFIG.getWebToken())) {
                Console.log(render("🔒 WebUI 访问口令鉴权已开启", "yellow"));
            }
            server.join();
        } catch (Exception e) {
            Console.error(e, render("✖ Startup failed.", "red"));
        }
    }

    private ServletContextHandler createServletContext() {
        ServletContextHandler context = new ServletContextHandler("/");
        context.setBaseResource(ResourceFactory.of(context)
                .newResource(WebServer.class.getClassLoader().getResource("static")));
        return context;
    }

    private void registerServlets(ServletContextHandler context) {
        context.addFilter(new FilterHolder(new WebAuthFilter()), "/*", EnumSet.of(DispatcherType.REQUEST));

        context.addServlet(AuthServlet.class, "/auth/status");
        context.addServlet(AuthServlet.class, "/auth/login");
        context.addServlet(AuthServlet.class, "/auth/logout");
        context.addServlet(BookFetchServlet.class, "/book-fetch");
        context.addServlet(BookTocPreviewServlet.class, "/book-toc");
        context.addServlet(BookDownloadServlet.class, "/book-download");
        context.addServlet(LocalBookListServlet.class, "/local-books");
        context.addServlet(AggregatedSearchServlet.class, "/search/aggregated");
        context.addServlet(SingleSearchServlet.class, "/search/single");
        context.addServlet(BatchDownloadServlet.class, "/batch-download");
        context.addServlet(DownloadTaskServlet.class, "/tasks");
        context.addServlet(DownloadTaskServlet.class, "/tasks/cancel");
        context.addServlet(DownloadTaskServlet.class, "/tasks/clear");
        context.addServlet(DownloadProgressSseServlet.class, "/download-progress");
        context.addServlet(ConfigServlet.class, "/config");
        context.addServlet(BookDeleteServlet.class, "/book-delete");
        context.addServlet(SourceListServlet.class, "/sources");
        context.addServlet(SourceListServlet.class, "/sources/check");
        context.addServlet(SourceListServlet.class, "/sources/files");
        context.addServlet(SourceListServlet.class, "/sources/reload");
        context.addServlet(SuggestionServlet.class, "/suggestion");

        ServletHolder staticHolder = new ServletHolder("default", DefaultServlet.class);
        // 不显示目录列表，但子文件依然可访问
        staticHolder.setInitParameter("dirAllowed", "false");
        context.addServlet(staticHolder, "/");
    }

}
