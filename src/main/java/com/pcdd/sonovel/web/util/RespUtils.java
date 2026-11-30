package com.pcdd.sonovel.web.util;

import cn.hutool.json.JSONUtil;
import com.pcdd.sonovel.web.model.JsonResponse;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import lombok.SneakyThrows;
import lombok.experimental.UtilityClass;

import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;

@UtilityClass
public class RespUtils {

    public void writeJson(HttpServletResponse resp, Object data) {
        writeJson(resp, JsonResponse.ok(data));
    }

    public void writeError(HttpServletResponse resp, int code, String message) {
        writeJson(resp, JsonResponse.error(code, message));
    }

    @SneakyThrows
    public <T> T readJsonBody(HttpServletRequest req, Class<T> clazz) {
        String body = new String(req.getInputStream().readAllBytes(), StandardCharsets.UTF_8);
        return JSONUtil.toBean(body, clazz);
    }

    @SneakyThrows
    private void writeJson(HttpServletResponse resp, JsonResponse<?> response) {
        resp.setStatus(response.getCode());
        resp.setContentType("application/json;charset=UTF-8");
        resp.setCharacterEncoding("UTF-8");
        try (PrintWriter writer = resp.getWriter()) {
            writer.println(JSONUtil.toJsonStr(response));
        }
    }

}
