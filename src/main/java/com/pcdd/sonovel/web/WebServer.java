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

import javax.imageio.ImageIO;
import java.awt.*;
import java.awt.image.BufferedImage;
import java.io.InputStream;
import java.net.BindException;
import java.net.URI;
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

        String displayHost = (StrUtil.isBlank(host) || "0.0.0.0".equals(host)) ? "localhost" : host;
        String accessUrl = "http://" + displayHost + ":" + port + "/";

        try {
            server.start();
            Console.log("SoNovel {}", "v" + AppConfigLoader.APP_CONFIG.getVersion());
            Console.log(render("✔ Web server started (Jetty {})", "green"), Jetty.VERSION);
            Console.log(render("➜ Local: {}", "blue"), accessUrl);
            if (StrUtil.isNotBlank(AppConfigLoader.APP_CONFIG.getWebToken())) {
                Console.log(render("🔒 WebUI 访问口令鉴权已开启", "yellow"));
            }

            initDesktopTrayAndOpenBrowser(server, accessUrl, port);
            server.join();
        } catch (Exception e) {
            if (isBindException(e) && !GraphicsEnvironment.isHeadless()) {
                openBrowserSilently(accessUrl);
                return;
            }
            Console.error(e, render("✖ Startup failed.", "red"));
        }
    }

    private boolean isBindException(Throwable t) {
        while (t != null) {
            if (t instanceof BindException) {
                return true;
            }
            t = t.getCause();
        }
        return false;
    }

    private void initDesktopTrayAndOpenBrowser(Server server, String accessUrl, int port) {
        if (GraphicsEnvironment.isHeadless()) {
            return;
        }
        try {
            openBrowserSilently(accessUrl);
            if (!SystemTray.isSupported()) {
                return;
            }
            Image icon = loadTrayImage();
            PopupMenu menu = new PopupMenu();

            MenuItem openItem = new MenuItem("打开 WebUI (" + port + ")");
            openItem.addActionListener(e -> openBrowserSilently(accessUrl));

            MenuItem exitItem = new MenuItem("退出 SoNovel");
            exitItem.addActionListener(e -> {
                try {
                    server.stop();
                } catch (Exception ignored) {
                }
                System.exit(0);
            });

            menu.add(openItem);
            menu.addSeparator();
            menu.add(exitItem);

            TrayIcon trayIcon = new TrayIcon(icon, "SoNovel WebUI (" + port + ")", menu);
            trayIcon.setImageAutoSize(true);
            trayIcon.addActionListener(e -> openBrowserSilently(accessUrl));
            SystemTray.getSystemTray().add(trayIcon);
        } catch (Throwable ignored) {
        }
    }

    private void openBrowserSilently(String url) {
        try {
            if (Desktop.isDesktopSupported() && Desktop.getDesktop().isSupported(Desktop.Action.BROWSE)) {
                Desktop.getDesktop().browse(URI.create(url));
            }
        } catch (Throwable ignored) {
        }
    }

    private Image loadTrayImage() {
        try (InputStream is = WebServer.class.getResourceAsStream("/static/logo.png")) {
            if (is != null) {
                BufferedImage img = ImageIO.read(is);
                if (img != null) {
                    return img;
                }
            }
        } catch (Exception ignored) {
        }
        BufferedImage fallback = new BufferedImage(16, 16, BufferedImage.TYPE_INT_ARGB);
        Graphics2D g = fallback.createGraphics();
        g.setColor(new Color(79, 70, 229));
        g.fillRoundRect(1, 1, 14, 14, 4, 4);
        g.setColor(Color.WHITE);
        g.drawString("S", 4, 12);
        g.dispose();
        return fallback;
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
