package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.web.filter.WebAuthFilter;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.Cookie;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.Map;

public class AuthServlet extends HttpServlet {

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        String expected = AppConfigLoader.APP_CONFIG.getWebToken();
        boolean required = StrUtil.isNotBlank(expected);
        boolean authenticated = WebAuthFilter.isAuthenticated(req, expected);
        RespUtils.writeJson(resp, Map.of(
                "required", required,
                "authenticated", authenticated
        ));
    }

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        String uri = req.getRequestURI();
        if (uri.endsWith("/logout")) {
            Cookie cookie = new Cookie(WebAuthFilter.COOKIE_NAME, "");
            cookie.setPath("/");
            cookie.setHttpOnly(true);
            cookie.setMaxAge(0);
            resp.addCookie(cookie);
            RespUtils.writeJson(resp, Map.of("authenticated", false));
            return;
        }

        String expected = AppConfigLoader.APP_CONFIG.getWebToken();
        if (StrUtil.isBlank(expected)) {
            RespUtils.writeJson(resp, Map.of("authenticated", true));
            return;
        }

        Map<?, ?> body = RespUtils.readJsonBody(req, Map.class);
        String token = body != null && body.get("token") != null ? String.valueOf(body.get("token")) : "";
        boolean ok = MessageDigest.isEqual(
                expected.getBytes(StandardCharsets.UTF_8),
                token.getBytes(StandardCharsets.UTF_8)
        );
        if (!ok) {
            RespUtils.writeError(resp, 401, "访问口令错误");
            return;
        }

        Cookie cookie = new Cookie(WebAuthFilter.COOKIE_NAME, token);
        cookie.setPath("/");
        cookie.setHttpOnly(true);
        cookie.setMaxAge(7 * 24 * 3600);
        resp.addCookie(cookie);
        RespUtils.writeJson(resp, Map.of("authenticated", true));
    }

}
