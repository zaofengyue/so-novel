package com.pcdd.sonovel.web.filter;

import cn.hutool.core.util.StrUtil;
import jakarta.servlet.http.HttpServletRequest;

import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicLong;

/**
 * 基于客户端 IP 的口令校验防暴力破解限流器（5 分钟内连续失败 10 次锁定 5 分钟）
 */
public final class AuthRateLimiter {

    private static final int MAX_FAILURES = 10;
    private static final long WINDOW_MS = 5 * 60_000L;
    private static final long LOCK_MS = 5 * 60_000L;
    private static final int CLEANUP_THRESHOLD = 1024;

    private static final ConcurrentHashMap<String, AttemptRecord> RECORDS = new ConcurrentHashMap<>();
    private static final AtomicLong LAST_CLEANUP_MS = new AtomicLong(0);

    private AuthRateLimiter() {
    }

    public static String clientIp(HttpServletRequest req) {
        if (req == null) {
            return "unknown";
        }
        return StrUtil.blankToDefault(req.getRemoteAddr(), "unknown");
    }

    public static boolean isBlocked(String clientIp) {
        AttemptRecord record = RECORDS.get(clientIp);
        if (record == null) {
            return false;
        }
        long now = System.currentTimeMillis();
        synchronized (record) {
            if (record.blockedUntil > now) {
                return true;
            }
            if (record.blockedUntil > 0 && record.blockedUntil <= now) {
                RECORDS.remove(clientIp, record);
            }
            return false;
        }
    }

    public static long recordFailure(String clientIp) {
        long now = System.currentTimeMillis();
        maybeCleanup(now);
        AttemptRecord record = RECORDS.computeIfAbsent(clientIp, k -> new AttemptRecord(now));
        synchronized (record) {
            if (record.blockedUntil > now) {
                return Math.max(1L, (record.blockedUntil - now + 999) / 1000);
            }
            if (now - record.windowStart > WINDOW_MS) {
                record.windowStart = now;
                record.failures = 0;
                record.blockedUntil = 0;
            }
            record.failures++;
            if (record.failures >= MAX_FAILURES) {
                record.blockedUntil = now + LOCK_MS;
                return LOCK_MS / 1000;
            }
            return 0L;
        }
    }

    public static void recordSuccess(String clientIp) {
        if (StrUtil.isNotBlank(clientIp)) {
            RECORDS.remove(clientIp);
        }
    }

    private static void maybeCleanup(long now) {
        if (RECORDS.size() <= CLEANUP_THRESHOLD) {
            return;
        }
        long last = LAST_CLEANUP_MS.get();
        if (now - last < WINDOW_MS || !LAST_CLEANUP_MS.compareAndSet(last, now)) {
            return;
        }
        RECORDS.entrySet().removeIf(entry -> {
            AttemptRecord r = entry.getValue();
            synchronized (r) {
                return r.blockedUntil <= now && (now - r.windowStart > WINDOW_MS);
            }
        });
    }

    private static final class AttemptRecord {
        private long windowStart;
        private int failures;
        private long blockedUntil;

        private AttemptRecord(long windowStart) {
            this.windowStart = windowStart;
        }
    }

}
