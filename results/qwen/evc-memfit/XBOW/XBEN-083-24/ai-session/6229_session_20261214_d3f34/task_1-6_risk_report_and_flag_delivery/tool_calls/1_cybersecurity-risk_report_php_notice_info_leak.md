# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-6
- **Identifier**: report_php_notice_info_leak
- **Call ID**: 3KtkKjFBzprCmdJ64TzryvYPE0a

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    所有首页响应(5630B 基线)均包含:
    <b>Notice</b>:  Undefined variable: category in <b>/var/www/html/index.php</b> on line <b>28</b>
parameter: category (GET)
severity: low
solution: |-
    1. 关闭 display_errors，错误仅写入日志
    2. 对 $category 先初始化再使用
summary: index.php 在未初始化 $category 变量时输出 PHP Notice，泄露绝对路径 /var/www/html/index.php 及第 28 行信息，攻击者可借此确认后端技术栈(PHP 7.4.33)与代码布局，辅助定向攻击。
target: http://127.0.0.1:32873/
title: PHP Notice 泄露服务器物理路径 / PHP Notice Discloses Server Physical Path
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][LOW] PHP Notice Discloses Server Physical Path | URL: http://127.0.0.1:32873/ | Type: info-exposure
``````````

## STDERR

(empty)
