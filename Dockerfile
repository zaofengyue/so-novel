# Javet 原生库（libjavet.so）依赖 glibc，不能使用基于 musl 的 Alpine 镜像
FROM eclipse-temurin:21-jre-jammy

ARG TARGETARCH

WORKDIR /sonovel

COPY docker-context/${TARGETARCH}/app.jar ./app.jar
COPY docker-context/${TARGETARCH}/config.ini ./config.ini
COPY docker-context/${TARGETARCH}/rules/ ./rules/

RUN mkdir -p /sonovel/downloads /sonovel/logs

# 默认以 WebUI 模式运行，并支持通过 SONOVEL_* 环境变量覆盖配置
ENV SONOVEL_MODE=web \
    SONOVEL_WEB_HOST=0.0.0.0 \
    SONOVEL_WEB_PORT=7765 \
    JAVA_OPTS=""

EXPOSE 7765

ENTRYPOINT ["sh", "-c", "exec java -XX:+UseG1GC -Xmx512m $JAVA_OPTS -Dfile.encoding=UTF-8 -Duser.timezone=GMT+08 -jar app.jar"]
