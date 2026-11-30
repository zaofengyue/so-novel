package com.pcdd.sonovel.exception;

/**
 * 爬取过程中发生不可恢复或配置要求中止时的业务异常（替代直接 System.exit）
 */
public class CrawlAbortedException extends RuntimeException {

    public CrawlAbortedException(String message) {
        super(message);
    }

    public CrawlAbortedException(String message, Throwable cause) {
        super(message, cause);
    }

}
