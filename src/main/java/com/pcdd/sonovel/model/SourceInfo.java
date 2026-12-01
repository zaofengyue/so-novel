package com.pcdd.sonovel.model;

import lombok.AllArgsConstructor;
import lombok.Builder;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@Builder
@NoArgsConstructor
@AllArgsConstructor
public class SourceInfo {

    private Integer id;
    private String name;
    private String url;
    private String comment;
    private boolean needProxy;
    private boolean disabled;
    private boolean searchSupported;
    private Integer delay;
    private Integer code;

}