package com.pcdd.sonovel.dsl.core;

import lombok.Getter;

@Getter
public class Step {

    String lang;
    String code;

    Step(String lang, String code) {
        this.lang = lang;
        this.code = code;
    }

}
