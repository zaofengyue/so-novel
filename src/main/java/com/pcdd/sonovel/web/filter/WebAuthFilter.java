package com.pcdd.sonovel.web.filter;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.*;
import jakarta.servlet.http.Cookie;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;

/**
 * 可选的 WebUI 口令鉴权过滤器：当 config.ini [web] token 或 SONOVEL_WEB_TOKEN 为空时自动放行
 */
public class WebAuthFilter implements Filter {

    public static final String COOKIE_NAME = "sonovel_token";
    public static final String HEADER_NAME = "X-Auth-Token";

    @Override
    public void doFilter(ServletRequest request, ServletResponse response, FilterChain chain)
            throws IOException, ServletException {
        HttpServletRequest req = (HttpServletRequest) request;
        HttpServletResponse resp = (HttpServletResponse) response;

        String expectedToken = AppConfigLoader.APP_CONFIG.getWebToken();
        if (StrUtil.isBlank(expectedToken)) {
            chain.doFilter(request, response);
            return;
        }

        String path = req.getRequestURI();
        if (isPublicPath(path)) {
            chain.doFilter(request, response);
            return;
        }

        String clientIp = AuthRateLimiter.clientIp(req);
        if (AuthRateLimiter.isBlocked(clientIp)) {
            RespUtils.writeError(resp, 429, "访问口令错误次数过多，请 5 分钟后再试");
            return;
        }

        String candidate = extractToken(req);
        if (matchesToken(candidate, expectedToken)) {
            AuthRateLimiter.recordSuccess(clientIp);
            chain.doFilter(request, response);
            return;
        }

        if (StrUtil.isNotBlank(candidate)) {
            long lockSec = AuthRateLimiter.recordFailure(clientIp);
            if (lockSec > 0) {
                RespUtils.writeError(resp, 429, "访问口令错误次数过多，请 5 分钟后再试");
                return;
            }
        }

        RespUtils.writeError(resp, 401, "未授权：请输入 WebUI 访问口令");
    }

    public static boolean isAuthenticated(HttpServletRequest req, String expectedToken) {
        if (StrUtil.isBlank(expectedToken)) {
            return true;
        }
        return matchesToken(extractToken(req), expectedToken);
    }

    private static String extractToken(HttpServletRequest req) {
        String candidate = req.getHeader(HEADER_NAME);
        if (StrUtil.isBlank(candidate) && req.getCookies() != null) {
            for (Cookie c : req.getCookies()) {
                if (COOKIE_NAME.equals(c.getName())) {
                    candidate = c.getValue();
                    break;
                }
            }
        }
        return candidate;
    }

    private static boolean matchesToken(String candidate, String expectedToken) {
        if (StrUtil.isBlank(candidate) || StrUtil.isBlank(expectedToken)) {
            return false;
        }
        return MessageDigest.isEqual(
                expectedToken.getBytes(StandardCharsets.UTF_8),
                candidate.getBytes(StandardCharsets.UTF_8)
        );
    }

    private boolean isPublicPath(String path) {
        return "/".equals(path)
                || "/index.html".equals(path)
                || "/favicon.ico".equals(path)
                || "/logo.png".equals(path)
                || path.startsWith("/css/")
                || path.startsWith("/js/")
                || path.startsWith("/auth/");
    }

}
