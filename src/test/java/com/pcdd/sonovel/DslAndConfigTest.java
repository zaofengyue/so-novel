package com.pcdd.sonovel;

import com.pcdd.sonovel.context.CrawlContext;
import com.pcdd.sonovel.context.HttpClientRouter;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.dsl.core.DSLParser;
import com.pcdd.sonovel.dsl.core.StepEngine;
import com.pcdd.sonovel.dsl.executor.ExecutorRegistry;
import com.pcdd.sonovel.dsl.executor.impl.JavaExecutor;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Rule;
import com.pcdd.sonovel.utils.LogUtils;
import com.pcdd.sonovel.web.filter.AuthRateLimiter;
import com.pcdd.sonovel.web.service.WebLogBuffer;
import com.pcdd.sonovel.web.servlet.ConfigServlet;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.*;

class DslAndConfigTest {

    @Test
    void dslParserShouldIgnoreAtInsideJsCode() {
        String dsl = "#content@js:r=r.replace(/user@example\\.com/g,'[email]');@java:base64.decode()";
        DSLParser.Result res = DSLParser.parse(dsl);

        assertEquals("#content", res.getInit());
        assertEquals(2, res.getSteps().size());
        assertEquals("js", res.getSteps().get(0).getLang());
        assertEquals("r=r.replace(/user@example\\.com/g,'[email]');", res.getSteps().get(0).getCode());
        assertEquals("java", res.getSteps().get(1).getLang());
        assertEquals("base64.decode()", res.getSteps().get(1).getCode());
    }

    @Test
    void dslParserShouldHandleNullGracefully() {
        DSLParser.Result res = DSLParser.parse(null);
        assertNotNull(res);
        assertEquals("", res.getInit());
        assertTrue(res.getSteps().isEmpty());
    }

    @Test
    void stepEngineShouldExecuteJavaStep() {
        ExecutorRegistry registry = new ExecutorRegistry();
        registry.register("java", new JavaExecutor());
        StepEngine engine = new StepEngine(registry);

        String out = engine.run("@java:string.replace('foo','bar')", "hello foo");
        assertEquals("hello bar", out);
    }

    @Test
    void httpClientRouterShouldRouteByNeedProxyFlag() {
        AppConfig cfg = AppConfigLoader.snapshot();
        cfg.setProxyEnabled(1);
        cfg.setProxyHost("127.0.0.1");
        cfg.setProxyPort(7890);

        HttpClientRouter router = HttpClientRouter.forConfig(cfg);
        Rule directRule = new Rule();
        directRule.setNeedProxy(false);
        Rule proxyRule = new Rule();
        proxyRule.setNeedProxy(true);

        assertNull(router.select(directRule).proxy());
        assertNotNull(router.select(proxyRule).proxy());
    }

    @Test
    void configValidationShouldCheckBounds() {
        AppConfig cfg = AppConfigLoader.snapshot();
        cfg.setConcurrency(0);
        assertNotNull(ConfigServlet.validateConfig(cfg));

        cfg.setConcurrency(101);
        assertNotNull(ConfigServlet.validateConfig(cfg));

        cfg.setConcurrency(-1);
        cfg.setMaxRetries(-1);
        assertNotNull(ConfigServlet.validateConfig(cfg));

        cfg.setMaxRetries(3);
        cfg.setProxyEnabled(1);
        cfg.setProxyHost("");
        assertNotNull(ConfigServlet.validateConfig(cfg));

        cfg.setProxyEnabled(0);
        cfg.setProxyPort(0);
        assertNull(ConfigServlet.validateConfig(cfg));
    }

    @Test
    void authRateLimiterAndLogSanitizerShouldWork() {
        String ip = "198.51.100.42";
        AuthRateLimiter.recordSuccess(ip);
        for (int i = 0; i < 9; i++) {
            assertEquals(0L, AuthRateLimiter.recordFailure(ip));
            assertFalse(AuthRateLimiter.isBlocked(ip));
        }
        assertTrue(AuthRateLimiter.recordFailure(ip) > 0);
        assertTrue(AuthRateLimiter.isBlocked(ip));
        AuthRateLimiter.recordSuccess(ip);
        assertFalse(AuthRateLimiter.isBlocked(ip));

        String redacted = LogUtils.sanitize("Authorization: Bearer topsecret\nCookie: a=1; b=2\nw_tsfp=secret123; password=mypass");
        assertFalse(redacted.contains("topsecret"));
        assertFalse(redacted.contains("a=1"));
        assertFalse(redacted.contains("secret123"));
        assertFalse(redacted.contains("mypass"));

        CrawlContext ctx = CrawlContext.create(AppConfigLoader.snapshot());
        ctx.recordFailedChapter("第1章 测试");
        assertEquals(1, ctx.getFailedChapters().size());

        assertThrows(IllegalArgumentException.class, () -> WebLogBuffer.readLogFile("../config.ini", 10));
        WebLogBuffer.clearRuntime();
        WebLogBuffer.install();
        try {
            System.out.println("\u001B[31m搜索出错 w_tsfp=secret_val\u001B[0m");
            System.out.print("Windows CRLF line\r\n");
            var lines = WebLogBuffer.getRuntimeLines(10);
            assertEquals(2, lines.size());
            assertTrue(lines.get(0).contains("搜索出错"));
            assertFalse(lines.get(0).contains("secret_val"));
            assertFalse(lines.get(0).contains("\u001B"));
            assertTrue(lines.get(1).contains("Windows CRLF line"));
        } finally {
            WebLogBuffer.clearRuntime();
            WebLogBuffer.uninstall();
        }
    }

}
