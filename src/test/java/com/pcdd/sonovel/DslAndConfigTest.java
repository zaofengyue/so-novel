package com.pcdd.sonovel;

import com.pcdd.sonovel.context.HttpClientRouter;
import com.pcdd.sonovel.core.AppConfigLoader;
import com.pcdd.sonovel.dsl.core.DSLParser;
import com.pcdd.sonovel.dsl.core.StepEngine;
import com.pcdd.sonovel.dsl.executor.ExecutorRegistry;
import com.pcdd.sonovel.dsl.executor.impl.JavaExecutor;
import com.pcdd.sonovel.model.AppConfig;
import com.pcdd.sonovel.model.Rule;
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

}
