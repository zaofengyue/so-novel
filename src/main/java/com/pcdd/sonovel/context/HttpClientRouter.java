package com.pcdd.sonovel.context;

import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Rule;
import okhttp3.OkHttpClient;

/**
 * 根据书源规则的 needProxy 标志在直连客户端与代理客户端之间自动路由
 */
public class HttpClientRouter {

    private final OkHttpClient directClient;
    private final OkHttpClient proxyClient;
    private final OkHttpClient overrideClient;

    private HttpClientRouter(OkHttpClient directClient, OkHttpClient proxyClient, OkHttpClient overrideClient) {
        this.directClient = directClient;
        this.proxyClient = proxyClient;
        this.overrideClient = overrideClient;
    }

    public static HttpClientRouter forConfig(AppConfig config) {
        OkHttpClient direct = OkHttpClientFactory.createDirect(config);
        OkHttpClient proxy = (config != null && config.getProxyEnabled() != null && config.getProxyEnabled() == 1)
                ? OkHttpClientFactory.create(config)
                : direct;
        return new HttpClientRouter(direct, proxy, null);
    }

    public static HttpClientRouter fixed(OkHttpClient client) {
        return new HttpClientRouter(client, client, client);
    }

    public OkHttpClient select(Rule rule) {
        if (overrideClient != null) {
            return overrideClient;
        }
        return (rule != null && rule.isNeedProxy()) ? proxyClient : directClient;
    }

    public OkHttpClient getDirectClient() {
        return overrideClient != null ? overrideClient : directClient;
    }

}
