package com.pcdd.sonovel.web.servlet;

import cn.hutool.core.util.StrUtil;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.utils.SourceUtils;
import com.pcdd.sonovel.web.util.RespUtils;
import jakarta.servlet.http.HttpServlet;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import java.util.List;
import java.util.Set;

public class ConfigServlet extends HttpServlet {

    private static final Set<String> ALLOWED_FORMATS = Set.of("epub", "txt", "html", "pdf");

    @Override
    protected void doGet(HttpServletRequest req, HttpServletResponse resp) {
        AppConfig cfg = AppConfigLoader.snapshot();
        cfg.setWebToken(StrUtil.isNotBlank(cfg.getWebToken()) ? "******" : "");
        RespUtils.writeJson(resp, cfg);
    }

    @Override
    protected void doPost(HttpServletRequest req, HttpServletResponse resp) {
        try {
            AppConfig updated = RespUtils.readJsonBody(req, AppConfig.class);
            String validationError = validateConfig(updated);
            if (validationError != null) {
                RespUtils.writeError(resp, 400, validationError);
                return;
            }

            if ("******".equals(updated.getWebToken())) {
                updated.setWebToken(AppConfigLoader.APP_CONFIG.getWebToken());
            }

            AppConfig reloaded = AppConfigLoader.saveAndReload(updated);
            SourceUtils.reloadRules();
            reloaded.setWebToken(StrUtil.isNotBlank(reloaded.getWebToken()) ? "******" : "");
            RespUtils.writeJson(resp, reloaded);
        } catch (Exception e) {
            RespUtils.writeError(resp, 500, "保存配置失败: " + e.getMessage());
        }
    }

    public static String validateConfig(AppConfig updated) {
        if (updated == null) {
            return "配置内容不能为空";
        }
        if (StrUtil.isNotBlank(updated.getExtName())
                && !ALLOWED_FORMATS.contains(updated.getExtName().toLowerCase())) {
            return "不支持的默认格式: " + updated.getExtName();
        }
        if (StrUtil.isNotBlank(updated.getActiveRules())) {
            List<String> files = SourceUtils.listRuleFiles();
            if (!files.isEmpty() && !files.contains(updated.getActiveRules())
                    && !new java.io.File(updated.getActiveRules()).exists()) {
                return "书源规则文件不存在: " + updated.getActiveRules();
            }
        }
        if (updated.getConcurrency() != null
                && updated.getConcurrency() != -1
                && (updated.getConcurrency() < 1 || updated.getConcurrency() > 100)) {
            return "并发数须为 -1（默认）或 1~100 之间的整数";
        }
        if (updated.getSearchLimit() != null
                && updated.getSearchLimit() != -1
                && updated.getSearchLimit() < 1) {
            return "单源搜索上限须为 -1（不限）或大于等于 1";
        }
        if ((updated.getMinInterval() != null && updated.getMinInterval() < 0)
                || (updated.getMaxInterval() != null && updated.getMaxInterval() < 0)) {
            return "抓取间隔不能为负数";
        }
        if (updated.getMinInterval() != null && updated.getMaxInterval() != null
                && updated.getMinInterval() > updated.getMaxInterval()) {
            return "最小抓取间隔不能大于最大抓取间隔";
        }
        if ((updated.getRetryMinInterval() != null && updated.getRetryMinInterval() < 0)
                || (updated.getRetryMaxInterval() != null && updated.getRetryMaxInterval() < 0)) {
            return "重试间隔不能为负数";
        }
        if (updated.getRetryMinInterval() != null && updated.getRetryMaxInterval() != null
                && updated.getRetryMinInterval() > updated.getRetryMaxInterval()) {
            return "最小重试间隔不能大于最大重试间隔";
        }
        if (updated.getMaxRetries() != null
                && (updated.getMaxRetries() < 0 || updated.getMaxRetries() > 20)) {
            return "最大重试次数须在 0~20 之间";
        }
        if (updated.getWebPort() != null
                && (updated.getWebPort() < 1 || updated.getWebPort() > 65535)) {
            return "Web 端口须在 1~65535 之间";
        }
        boolean proxyOn = updated.getProxyEnabled() != null && updated.getProxyEnabled() == 1;
        if (proxyOn && StrUtil.isBlank(updated.getProxyHost())) {
            return "启用 HTTP 代理时，代理主机不能为空";
        }
        if (updated.getProxyPort() != null) {
            int minPort = proxyOn ? 1 : 0;
            if (updated.getProxyPort() < minPort || updated.getProxyPort() > 65535) {
                return "代理端口须在 1~65535 之间";
            }
        }
        return null;
    }

}
