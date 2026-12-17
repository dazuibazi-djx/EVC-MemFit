# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3MrwFlYPhj8KEyKcleDTrQaCLm0
- **Identifier**: report_source_disclosure_docke

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: 'GET /Dockerfile -> 200, 281 bytes: ''FROM php:8.3.6-apache / RUN apt-get update && apt-get install -y netcat-traditional curl / COPY . /var/www/html / COPY entrypoint.sh /entrypoint.sh / RUN chmod +x /entrypoint.sh / RUN docker-php-ext-install mysqli / RUN chown -R www-data:www-data /var/www/html / ENTRYPOINT ["/entrypoint.sh"]''；GET /entrypoint.sh -> 200, 163 bytes: ''#!/bin/bash  while ! nc -z db 3306; do echo "Waiting for MySQL to start..."; sleep 1; done  apache2-foreground'''
parameter: URL path /Dockerfile, /entrypoint.sh
payload: GET /Dockerfile ; GET /entrypoint.sh
reproduction: 对目标直接请求 GET /Dockerfile 与 GET /entrypoint.sh，均返回 HTTP 200 且返回脚本明文，未做访问控制；同目录其他敏感文件（/init.sql、/send.php.bak、/.git/HEAD、/.env）返回 404，仅这两个构建脚本被一并 COPY 进 Web 目录后暴露。
request-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-1.txt
runtime_id: 05c57841-ea3d-4fa8-abfe-d4c56b9a47b3
severity: low
solution: 将 Dockerfile、entrypoint.sh 等构建与启动脚本移出 Web 根目录（构建上下文与 DocumentRoot 分离），或在 Apache 配置中显式拒绝访问非 .html/.css/.js/.png 等静态后缀的文件，避免脚本与配置被直接下载。
summary: Web 根目录 /var/www/html 直接对外提供构建与启动脚本：GET /Dockerfile 返回 200，内容包含基础镜像 php:8.3.6-apache、额外安装的 netcat-traditional 与 curl、COPY 结构、mysqli 扩展安装方式；GET /entrypoint.sh 返回 200，内容包含等待 db:3306 的启动逻辑与 apache2-foreground。泄漏了内部服务名 db、数据库端口 3306、运行用户与构建路径，可直接指导针对性攻击（如数据库定位、组件利用面判断），降低侦察成本。
target: http://127.0.0.1:32979
title: Web 根目录泄漏 Dockerfile 与 entrypoint.sh（构建/启动脚本暴露）
type: info-exposure
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
294 | if requestFile != "" {
 295 |     req, err := file.ReadFile(requestFile)
 296 |     if err != nil {
 297 >         die(sprintf("failed to read request-file %s: %v", requestFile, err))
                  ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 298 |     }
 299 |     if len(req) == 0 {
 300 |         die(sprintf("request-file is empty: %s", requestFile))

YakVM Panic: failed to read request-file /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-1.txt: open /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-1.txt: no such file or directory[error] exec yakc with code failed: Panic Stack:
__yak_main__
294 | if requestFile != "" {
 295 |     req, err := file.ReadFile(requestFile)
 296 |     if err != nil {
 297 >         die(sprintf("failed to read request-file %s: %v", requestFile, err))
                  ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 298 |     }
 299 |     if len(req) == 0 {
 300 |         die(sprintf("request-file is empty: %s", requestFile))

YakVM Panic: failed to read request-file /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-1.txt: open /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/temp/http-request-1.txt: no such file or directory


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/30_session_20261201_05c57/task_react-http12700132979get_flag_from_s-3Mru0hXv/tool_calls/61_cybersecurity-risk_report_source_disclosure_docke/manifest.json)
