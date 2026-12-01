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
            if (updated == null) {
                RespUtils.writeError(resp, 400, "配置内容不能为空");
                return;
            }
            if (StrUtil.isNotBlank(updated.getExtName())
                    && !ALLOWED_FORMATS.contains(updated.getExtName().toLowerCase())) {
                RespUtils.writeError(resp, 400, "不支持的默认格式: " + updated.getExtName());
                return;
            }
            if (StrUtil.isNotBlank(updated.getActiveRules())) {
                List<String> files = SourceUtils.listRuleFiles();
                if (!files.isEmpty() && !files.contains(updated.getActiveRules())
                        && !new java.io.File(updated.getActiveRules()).exists()) {
                    RespUtils.writeError(resp, 400, "书源规则文件不存在: " + updated.getActiveRules());
                    return;
                }
            }
            if (updated.getMinInterval() != null && updated.getMaxInterval() != null
                    && updated.getMinInterval() > updated.getMaxInterval()) {
                RespUtils.writeError(resp, 400, "最小抓取间隔不能大于最大抓取间隔");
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

}
