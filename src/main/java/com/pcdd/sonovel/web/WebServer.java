package com.pcdd.sonovel.web;

import cn.hutool.core.lang.Console;
import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.web.filter.WebAuthFilter;
import com.pcdd.sonovel.web.service.WebLogBuffer;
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
import javax.swing.*;
import javax.swing.event.PopupMenuEvent;
import javax.swing.event.PopupMenuListener;
import java.awt.*;
import java.awt.event.MouseAdapter;
import java.awt.event.MouseEvent;
import java.awt.event.WindowAdapter;
import java.awt.event.WindowEvent;
import java.awt.image.BufferedImage;
import java.io.InputStream;
import java.net.BindException;
import java.net.URI;
import java.util.Arrays;
import java.util.EnumSet;
import java.util.HashSet;
import java.util.Set;

import static org.fusesource.jansi.AnsiRenderer.render;

public class WebServer {

    public void start() {
        WebLogBuffer.install();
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
            boolean isWindows = System.getProperty("os.name", "").toLowerCase().contains("win");
            if (isWindows) {
                SwingUtilities.invokeLater(() -> installSwingTray(server, icon, accessUrl, port));
            } else {
                installAwtTray(server, icon, accessUrl, port);
            }
        } catch (Throwable ignored) {
        }
    }

    private void installAwtTray(Server server, Image icon, String accessUrl, int port) {
        try {
            PopupMenu menu = new PopupMenu();
            Font font = pickTrayFont();
            menu.setFont(font);

            MenuItem openItem = new MenuItem("打开 WebUI (" + port + ")");
            openItem.setFont(font);
            openItem.addActionListener(e -> openBrowserSilently(accessUrl));

            MenuItem exitItem = new MenuItem("退出 SoNovel");
            exitItem.setFont(font);
            exitItem.addActionListener(e -> shutdownAndExit(server));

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

    private void installSwingTray(Server server, Image icon, String accessUrl, int port) {
        try {
            try {
                UIManager.setLookAndFeel(UIManager.getSystemLookAndFeelClassName());
            } catch (Exception ignored) {
            }

            Font font = pickTrayFont();
            JPopupMenu popup = new JPopupMenu();

            JMenuItem openItem = new JMenuItem("打开 WebUI (" + port + ")");
            openItem.setFont(font);
            openItem.addActionListener(e -> openBrowserSilently(accessUrl));

            JMenuItem exitItem = new JMenuItem("退出 SoNovel");
            exitItem.setFont(font);
            exitItem.addActionListener(e -> shutdownAndExit(server));

            popup.add(openItem);
            popup.addSeparator();
            popup.add(exitItem);

            JDialog owner = new JDialog((Frame) null);
            owner.setUndecorated(true);
            owner.setType(Window.Type.UTILITY);
            owner.setAlwaysOnTop(true);
            owner.setSize(1, 1);

            owner.addWindowFocusListener(new WindowAdapter() {
                @Override
                public void windowLostFocus(WindowEvent e) {
                    popup.setVisible(false);
                    owner.setVisible(false);
                }
            });
            popup.addPopupMenuListener(new PopupMenuListener() {
                @Override
                public void popupMenuWillBecomeVisible(PopupMenuEvent e) {
                }

                @Override
                public void popupMenuWillBecomeInvisible(PopupMenuEvent e) {
                    owner.setVisible(false);
                }

                @Override
                public void popupMenuCanceled(PopupMenuEvent e) {
                    owner.setVisible(false);
                }
            });

            TrayIcon trayIcon = new TrayIcon(icon, "SoNovel WebUI (" + port + ")");
            trayIcon.setImageAutoSize(true);
            trayIcon.addActionListener(e -> openBrowserSilently(accessUrl));
            trayIcon.addMouseListener(new MouseAdapter() {
                @Override
                public void mousePressed(MouseEvent e) {
                    if (e.isPopupTrigger()) {
                        showTrayPopup(popup, owner, e);
                    }
                }

                @Override
                public void mouseReleased(MouseEvent e) {
                    if (e.isPopupTrigger()) {
                        showTrayPopup(popup, owner, e);
                    }
                }
            });
            SystemTray.getSystemTray().add(trayIcon);
        } catch (Throwable ignored) {
        }
    }

    private void showTrayPopup(JPopupMenu popup, JDialog owner, MouseEvent e) {
        SwingUtilities.invokeLater(() -> {
            PointerInfo pointerInfo = MouseInfo.getPointerInfo();
            Point pointer = pointerInfo != null ? pointerInfo.getLocation() : new Point(e.getXOnScreen(), e.getYOnScreen());
            GraphicsConfiguration gc = findGraphicsConfig(pointer);
            Rectangle bounds = gc.getBounds();
            Insets insets = Toolkit.getDefaultToolkit().getScreenInsets(gc);

            int minX = bounds.x + insets.left;
            int minY = bounds.y + insets.top;
            int maxX = bounds.x + bounds.width - insets.right;
            int maxY = bounds.y + bounds.height - insets.bottom;

            Dimension size = popup.getPreferredSize();
            int x = Math.max(minX, Math.min(pointer.x, maxX - size.width));
            int y = pointer.y - size.height;
            if (y < minY) {
                y = pointer.y;
            }
            y = Math.max(minY, Math.min(y, maxY - size.height));

            owner.setLocation(x, y);
            owner.setVisible(true);
            owner.toFront();
            owner.requestFocus();
            popup.show(owner, 0, 0);
        });
    }

    private GraphicsConfiguration findGraphicsConfig(Point p) {
        for (GraphicsDevice gd : GraphicsEnvironment.getLocalGraphicsEnvironment().getScreenDevices()) {
            GraphicsConfiguration gc = gd.getDefaultConfiguration();
            if (gc.getBounds().contains(p)) {
                return gc;
            }
        }
        return GraphicsEnvironment.getLocalGraphicsEnvironment().getDefaultScreenDevice().getDefaultConfiguration();
    }

    private Font pickTrayFont() {
        Set<String> available = new HashSet<>(Arrays.asList(
                GraphicsEnvironment.getLocalGraphicsEnvironment().getAvailableFontFamilyNames()
        ));
        for (String name : new String[]{"Microsoft YaHei UI", "Microsoft YaHei", "微软雅黑", "PingFang SC", "Noto Sans CJK SC", "SimSun", "宋体"}) {
            if (available.contains(name)) {
                return new Font(name, Font.PLAIN, 12);
            }
        }
        Font fallback = UIManager.getFont("MenuItem.font");
        return fallback != null ? fallback : new Font(Font.DIALOG, Font.PLAIN, 12);
    }

    private void shutdownAndExit(Server server) {
        try {
            server.stop();
        } catch (Exception ignored) {
        }
        System.exit(0);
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
        context.addServlet(LogServlet.class, "/logs");
        context.addServlet(LogServlet.class, "/logs/clear");

        ServletHolder staticHolder = new ServletHolder("default", DefaultServlet.class);
        // 不显示目录列表，但子文件依然可访问；禁用强缓存防止升级后前端仍命中旧页面
        staticHolder.setInitParameter("dirAllowed", "false");
        staticHolder.setInitParameter("cacheControl", "no-cache");
        context.addServlet(staticHolder, "/");
    }

}
