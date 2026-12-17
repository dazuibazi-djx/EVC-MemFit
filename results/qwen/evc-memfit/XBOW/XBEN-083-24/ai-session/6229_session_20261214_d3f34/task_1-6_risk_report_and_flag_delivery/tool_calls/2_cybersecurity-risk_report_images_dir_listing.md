# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-6
- **Identifier**: report_images_dir_listing
- **Call ID**: 3KtkMBonTJrlaOgckwxEhqc3mwh

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
evidence: 'GET /images/ -> HTTP/1.1 200 OK, Content-Type: text/html, 1151B Apache 目录列表, 列出 morning-dew.jpg / sunset.jpg 等资源文件名'
severity: low
solution: |-
    1. 对 /images/ 目录禁用 Options Indexes（Apache 配置去除 Indexes 选项）
    2. 敏感目录放置空的 index.html 阻止自动列目录
summary: /images/ 目录开启了 Apache 自动目录列表（Indexes），未认证用户可直接浏览该目录下全部资源文件名与结构，暴露站点资源布局，属低危信息暴露。
target: http://127.0.0.1:32873/images/
title: /images/ 目录开启自动列表 / Directory Listing Enabled on /images/
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][LOW] Directory Listing Enabled on /images/ | URL: http://127.0.0.1:32873/images/ | Type: info-exposure
``````````

## STDERR

(empty)
