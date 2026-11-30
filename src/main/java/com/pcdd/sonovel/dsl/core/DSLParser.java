package com.pcdd.sonovel.dsl.core;

import lombok.Getter;
import lombok.experimental.UtilityClass;

import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

@UtilityClass
public class DSLParser {

    // 仅识别明确的引擎步骤前缀，避免脚本代码中的 '@'（如正则、字符串、JSDoc）被误切分
    private static final Pattern STEP_PREFIX_PATTERN = Pattern.compile("@(js|java):");

    @Getter
    public static class Result {
        String init;
        List<Step> steps = new ArrayList<>();
    }

    public Result parse(String input) {
        Result result = new Result();
        if (input == null) {
            result.init = "";
            return result;
        }

        Matcher matcher = STEP_PREFIX_PATTERN.matcher(input);
        if (!matcher.find()) {
            result.init = input;
            return result;
        }

        result.init = input.substring(0, matcher.start());

        do {
            String lang = matcher.group(1);
            int codeStart = matcher.end();
            boolean hasNext = matcher.find();
            int codeEnd = hasNext ? matcher.start() : input.length();
            String code = input.substring(codeStart, codeEnd).trim();
            result.steps.add(new Step(lang, code));
            if (!hasNext) {
                break;
            }
        } while (true);

        return result;
    }

}
