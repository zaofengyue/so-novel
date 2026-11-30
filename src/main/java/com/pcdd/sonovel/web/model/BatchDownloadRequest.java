package com.pcdd.sonovel.web.model;

import lombok.Data;

import java.util.List;

@Data
public class BatchDownloadRequest {

    private List<String> lines;
    private Integer sourceId;
    private String format;
    private String language;
    private Integer concurrency;

}
