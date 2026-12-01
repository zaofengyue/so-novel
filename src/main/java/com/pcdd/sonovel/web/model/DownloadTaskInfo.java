package com.pcdd.sonovel.web.model;

import lombok.Builder;
import lombok.Data;

import java.util.List;

@Data
@Builder
public class DownloadTaskInfo {

    private String taskId;
    private String url;
    private Integer sourceId;
    private String sourceName;
    private String bookName;
    private String author;
    private String format;
    private Integer startChapter;
    private Integer endChapter;
    private DownloadTaskStatus status;
    private long completed;
    private int total;
    private Integer failedCount;
    private List<String> failedChapters;
    private String message;
    private Double elapsedSeconds;
    private long createdAt;
    private long updatedAt;

}
