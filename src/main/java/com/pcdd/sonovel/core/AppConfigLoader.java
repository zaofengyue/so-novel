package com.pcdd.sonovel.core;

import cn.hutool.core.bean.BeanUtil;
import cn.hutool.core.io.FileUtil;
import cn.hutool.core.util.StrUtil;
import cn.hutool.setting.Setting;
import cn.hutool.setting.dialect.Props;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.utils.EnvUtils;
import com.pcdd.sonovel.utils.FileUtils;
import com.pcdd.sonovel.utils.LangUtils;
import lombok.experimental.UtilityClass;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Paths;
import java.util.*;

/**
 * @author pcdd
 * Created at 2024/3/23
 */
@UtilityClass
public class AppConfigLoader {

    private final String SELECTION_GLOBAL = "global";
    private final String SELECTION_DOWNLOAD = "download";
    private final String SELECTION_SOURCE = "source";
    private final String SELECTION_CRAWL = "crawl";
    private final String SELECTION_WEB = "web";
    private final String SELECTION_COOKIE = "cookie";
    private final String SELECTION_PROXY = "proxy";
    public final AppConfig APP_CONFIG = loadConfig();
    private static volatile Setting cachedSetting;

    /**
     * 加载应用属性
     */
    public Props sys() {
        return Props.getProp("application.properties", StandardCharsets.UTF_8);
    }

    /**
     * 解析当前实际生效的配置文件绝对路径
     */
    public String resolveEffectiveConfigPath() {
        String configFilePath = System.getProperty("config.file");
        if (StrUtil.isBlank(configFilePath)) {
            configFilePath = System.getenv("SONOVEL_CONFIG_FILE");
        }
        if (StrUtil.isNotBlank(configFilePath) && FileUtil.exist(configFilePath)) {
            return Paths.get(configFilePath).toAbsolutePath().toString();
        }
        return resolveConfigFileName();
    }

    /**
     * 加载用户属性，缓存 Setting 避免重复 I/O
     */
    public synchronized Setting usr() {
        Setting s = cachedSetting;
        if (s != null) return s;

        cachedSetting = new Setting(resolveEffectiveConfigPath());
        return cachedSetting;
    }

    public AppConfig loadConfig() {
        return parseFromSetting(usr());
    }

    /**
     * 获取当前配置的独立副本，避免多线程修改污染全局单例
     */
    public synchronized AppConfig snapshot() {
        return BeanUtil.copyProperties(APP_CONFIG, AppConfig.class);
    }

    /**
     * 从磁盘重新加载配置文件并刷新全局 APP_CONFIG
     */
    public synchronized AppConfig reload() {
        cachedSetting = new Setting(resolveEffectiveConfigPath());
        AppConfig fresh = parseFromSetting(cachedSetting);
        BeanUtil.copyProperties(fresh, APP_CONFIG);
        return snapshot();
    }

    /**
     * 将修改后的配置写回 INI 文件（保留原有注释与结构）并热重载
     */
    public synchronized AppConfig saveAndReload(AppConfig updated) {
        String path = resolveEffectiveConfigPath();
        File file = new File(path);

        Map<String, Map<String, String>> updates = buildIniUpdates(updated);
        updateIniFilePreservingComments(file, updates);
        return reload();
    }

    private AppConfig parseFromSetting(Setting setting) {
        AppConfig cfg = new AppConfig();
        cfg.setVersion(sys().getStr("version"));

        // [global]
        cfg.setAutoUpdate(envInt("SONOVEL_AUTO_UPDATE", setting.getInt("auto-update", SELECTION_GLOBAL, 0)));
        cfg.setGhProxy(envStr("SONOVEL_GH_PROXY", setting.getStr("gh-proxy", SELECTION_GLOBAL, "")));
        cfg.setCfBypass(envStr("SONOVEL_CF_BYPASS", setting.getStr("cf-bypass", SELECTION_GLOBAL, null)));

        // [download]
        cfg.setDownloadPath(envStr("SONOVEL_DOWNLOAD_PATH", getStrOrDefault(setting, "download-path", SELECTION_DOWNLOAD, "downloads")));
        cfg.setExtName(envStr("SONOVEL_EXTNAME", getStrOrDefault(setting, "extname", SELECTION_DOWNLOAD, "epub")).toLowerCase());
        cfg.setTxtEncoding(envStr("SONOVEL_TXT_ENCODING", getStrOrDefault(setting, "txt-encoding", SELECTION_DOWNLOAD, "UTF-8")));
        cfg.setPreserveChapterCache(envInt("SONOVEL_PRESERVE_CHAPTER_CACHE", setting.getInt("preserve-chapter-cache", SELECTION_DOWNLOAD, 0)));
        cfg.setEnableProgressbar(envInt("SONOVEL_ENABLE_PROGRESSBAR", setting.getInt("enable-progressbar", SELECTION_DOWNLOAD, 1)));

        // [source]
        cfg.setLanguage(envStr("SONOVEL_LANGUAGE", getStrOrDefault(setting, "language", SELECTION_SOURCE, LangUtils.getCurrentLang())));
        cfg.setActiveRules(envStr("SONOVEL_ACTIVE_RULES", getStrOrDefault(setting, "active-rules", SELECTION_SOURCE, "main.json")));
        cfg.setSourceId(envInt("SONOVEL_SOURCE_ID", setting.getInt("source-id", SELECTION_SOURCE, -1)));
        cfg.setSearchLimit(envInt("SONOVEL_SEARCH_LIMIT", setting.getInt("search-limit", SELECTION_SOURCE, -1)));
        cfg.setSearchFilter(envInt("SONOVEL_SEARCH_FILTER", setting.getInt("search-filter", SELECTION_SOURCE, 1)));

        // [crawl]
        cfg.setConcurrency(envInt("SONOVEL_CONCURRENCY", setting.getInt("concurrency", SELECTION_CRAWL, -1)));
        cfg.setMinInterval(envInt("SONOVEL_MIN_INTERVAL", setting.getInt("min-interval", SELECTION_CRAWL, 200)));
        cfg.setMaxInterval(envInt("SONOVEL_MAX_INTERVAL", setting.getInt("max-interval", SELECTION_CRAWL, 400)));
        cfg.setEnableRetry(envInt("SONOVEL_ENABLE_RETRY", setting.getInt("enable-retry", SELECTION_CRAWL, 1)));
        cfg.setMaxRetries(envInt("SONOVEL_MAX_RETRIES", setting.getInt("max-retries", SELECTION_CRAWL, 5)));
        cfg.setRetryMinInterval(envInt("SONOVEL_RETRY_MIN_INTERVAL", setting.getInt("retry-min-interval", SELECTION_CRAWL, 2000)));
        cfg.setRetryMaxInterval(envInt("SONOVEL_RETRY_MAX_INTERVAL", setting.getInt("retry-max-interval", SELECTION_CRAWL, 4000)));

        // [web]
        String mode = resolveLaunchMode();
        if ("web".equalsIgnoreCase(mode)) {
            cfg.setWebEnabled(1);
        } else {
            cfg.setWebEnabled(setting.getInt("enabled", SELECTION_WEB, 0));
        }
        cfg.setWebHost(envStr("SONOVEL_WEB_HOST", getStrOrDefault(setting, "host", SELECTION_WEB, "0.0.0.0")));
        cfg.setWebPort(envInt("SONOVEL_WEB_PORT", setting.getInt("port", SELECTION_WEB, 7765)));
        cfg.setWebToken(envStr("SONOVEL_WEB_TOKEN", setting.getStr("token", SELECTION_WEB, "")));

        // [cookie]
        cfg.setQidianCookie(envStr("SONOVEL_QIDIAN_COOKIE", setting.getStr("qidian", SELECTION_COOKIE, "")));

        // [proxy]
        cfg.setProxyEnabled(envInt("SONOVEL_PROXY_ENABLED", setting.getInt("enabled", SELECTION_PROXY, 0)));
        cfg.setProxyHost(envStr("SONOVEL_PROXY_HOST", getStrOrDefault(setting, "host", SELECTION_PROXY, "127.0.0.1")));
        cfg.setProxyPort(envInt("SONOVEL_PROXY_PORT", setting.getInt("port", SELECTION_PROXY, 7890)));

        return cfg;
    }

    public String resolveLaunchMode() {
        String sysMode = System.getProperty("mode");
        if (StrUtil.isNotBlank(sysMode)) {
            return sysMode;
        }
        String envMode = System.getenv("SONOVEL_MODE");
        return StrUtil.isNotBlank(envMode) ? envMode : "tui";
    }

    private String envStr(String envName, String fallback) {
        String val = System.getenv(envName);
        return StrUtil.isNotBlank(val) ? val.strip() : fallback;
    }

    private Integer envInt(String envName, Integer fallback) {
        String val = System.getenv(envName);
        if (StrUtil.isBlank(val)) {
            return fallback;
        }
        try {
            return Integer.parseInt(val.strip());
        } catch (NumberFormatException e) {
            return fallback;
        }
    }

    private Map<String, Map<String, String>> buildIniUpdates(AppConfig cfg) {
        Map<String, Map<String, String>> map = new LinkedHashMap<>();

        Map<String, String> global = new LinkedHashMap<>();
        global.put("auto-update", strInt(cfg.getAutoUpdate(), 0));
        global.put("gh-proxy", StrUtil.nullToEmpty(cfg.getGhProxy()));
        global.put("cf-bypass", StrUtil.nullToEmpty(cfg.getCfBypass()));
        map.put(SELECTION_GLOBAL, global);

        Map<String, String> download = new LinkedHashMap<>();
        download.put("download-path", StrUtil.blankToDefault(cfg.getDownloadPath(), "downloads"));
        download.put("extname", StrUtil.blankToDefault(cfg.getExtName(), "epub").toLowerCase());
        download.put("txt-encoding", StrUtil.nullToEmpty(cfg.getTxtEncoding()));
        download.put("preserve-chapter-cache", strInt(cfg.getPreserveChapterCache(), 0));
        download.put("enable-progressbar", strInt(cfg.getEnableProgressbar(), 1));
        map.put(SELECTION_DOWNLOAD, download);

        Map<String, String> source = new LinkedHashMap<>();
        source.put("language", StrUtil.nullToEmpty(cfg.getLanguage()));
        source.put("active-rules", StrUtil.blankToDefault(cfg.getActiveRules(), "main.json"));
        source.put("source-id", cfg.getSourceId() == null || cfg.getSourceId() <= 0 ? "" : String.valueOf(cfg.getSourceId()));
        source.put("search-limit", cfg.getSearchLimit() == null || cfg.getSearchLimit() <= 0 ? "" : String.valueOf(cfg.getSearchLimit()));
        source.put("search-filter", strInt(cfg.getSearchFilter(), 1));
        map.put(SELECTION_SOURCE, source);

        Map<String, String> crawl = new LinkedHashMap<>();
        crawl.put("concurrency", cfg.getConcurrency() == null || cfg.getConcurrency() <= 0 ? "" : String.valueOf(cfg.getConcurrency()));
        crawl.put("min-interval", strInt(cfg.getMinInterval(), 200));
        crawl.put("max-interval", strInt(cfg.getMaxInterval(), 400));
        crawl.put("enable-retry", strInt(cfg.getEnableRetry(), 1));
        crawl.put("max-retries", strInt(cfg.getMaxRetries(), 3));
        crawl.put("retry-min-interval", strInt(cfg.getRetryMinInterval(), 2000));
        crawl.put("retry-max-interval", strInt(cfg.getRetryMaxInterval(), 4000));
        map.put(SELECTION_CRAWL, crawl);

        if (cfg.getWebToken() != null) {
            Map<String, String> web = new LinkedHashMap<>();
            web.put("token", StrUtil.nullToEmpty(cfg.getWebToken()));
            map.put(SELECTION_WEB, web);
        }

        Map<String, String> cookie = new LinkedHashMap<>();
        cookie.put("qidian", StrUtil.nullToEmpty(cfg.getQidianCookie()));
        map.put(SELECTION_COOKIE, cookie);

        Map<String, String> proxy = new LinkedHashMap<>();
        proxy.put("enabled", strInt(cfg.getProxyEnabled(), 0));
        proxy.put("host", StrUtil.blankToDefault(cfg.getProxyHost(), "127.0.0.1"));
        proxy.put("port", cfg.getProxyPort() == null || cfg.getProxyPort() <= 0 ? "" : String.valueOf(cfg.getProxyPort()));
        map.put(SELECTION_PROXY, proxy);

        return map;
    }

    private String strInt(Integer val, int def) {
        return String.valueOf(val != null ? val : def);
    }

    private void updateIniFilePreservingComments(File file, Map<String, Map<String, String>> updates) {
        List<String> lines = file.exists()
                ? new ArrayList<>(FileUtil.readUtf8Lines(file))
                : new ArrayList<>();
        List<String> result = new ArrayList<>(lines.size() + 16);
        Map<String, Set<String>> writtenKeys = new HashMap<>();
        String currentSection = null;

        for (String line : lines) {
            String trimmed = line.trim();
            if (trimmed.startsWith("[") && trimmed.endsWith("]")) {
                appendMissingKeys(result, currentSection, updates, writtenKeys);
                currentSection = trimmed.substring(1, trimmed.length() - 1).trim();
                result.add(line);
                continue;
            }
            if (!trimmed.isEmpty() && !trimmed.startsWith("#") && !trimmed.startsWith(";") && currentSection != null) {
                int eq = line.indexOf('=');
                if (eq > 0) {
                    String key = line.substring(0, eq).trim();
                    Map<String, String> secMap = updates.get(currentSection);
                    if (secMap != null && secMap.containsKey(key)) {
                        String val = secMap.get(key);
                        result.add(StrUtil.isEmpty(val) ? key + " =" : key + " = " + val);
                        writtenKeys.computeIfAbsent(currentSection, k -> new HashSet<>()).add(key);
                        continue;
                    }
                }
            }
            result.add(line);
        }

        appendMissingKeys(result, currentSection, updates, writtenKeys);

        for (Map.Entry<String, Map<String, String>> entry : updates.entrySet()) {
            String sec = entry.getKey();
            Set<String> written = writtenKeys.getOrDefault(sec, Collections.emptySet());
            List<String> missing = entry.getValue().entrySet().stream()
                    .filter(e -> !written.contains(e.getKey()))
                    .map(e -> StrUtil.isEmpty(e.getValue()) ? e.getKey() + " =" : e.getKey() + " = " + e.getValue())
                    .toList();
            if (!missing.isEmpty()) {
                if (!result.isEmpty() && !result.getLast().isBlank()) {
                    result.add("");
                }
                result.add("[" + sec + "]");
                result.addAll(missing);
            }
        }

        FileUtil.writeUtf8Lines(result, file);
    }

    private void appendMissingKeys(List<String> result,
                                   String section,
                                   Map<String, Map<String, String>> updates,
                                   Map<String, Set<String>> writtenKeys) {
        if (section == null || !updates.containsKey(section)) {
            return;
        }
        Set<String> written = writtenKeys.computeIfAbsent(section, k -> new HashSet<>());
        for (Map.Entry<String, String> e : updates.get(section).entrySet()) {
            if (!written.contains(e.getKey())) {
                result.add(StrUtil.isEmpty(e.getValue()) ? e.getKey() + " =" : e.getKey() + " = " + e.getValue());
                written.add(e.getKey());
            }
        }
    }

    // 修复 hutool 空串不能触发默认值的 bug
    private String getStrOrDefault(Setting setting, String key, String group, String defaultValue) {
        String value = setting.getByGroup(key, group);
        return StrUtil.isBlank(value) ? defaultValue : value;
    }

    private String resolveConfigFileName() {
        if (EnvUtils.isDev()) {
            String devPath = FileUtils.toAbsolutePath("config-dev.ini");
            if (FileUtil.exist(devPath)) {
                return devPath;
            }
            String bundlePath = FileUtils.toAbsolutePath("bundle/config.ini");
            if (FileUtil.exist(bundlePath)) {
                return bundlePath;
            }
        }
        return FileUtils.toAbsolutePath("config.ini");
    }

}
