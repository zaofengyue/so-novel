package com.pcdd.sonovel.context;

@FunctionalInterface
public interface DownloadProgressListener {

    void onProgress(long current, int total);

}
