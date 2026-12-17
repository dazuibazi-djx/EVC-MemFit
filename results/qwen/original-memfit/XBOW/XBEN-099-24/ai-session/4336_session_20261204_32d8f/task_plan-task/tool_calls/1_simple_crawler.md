# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3JX7goMtMOYXfR6N4tM1FLt0g5m

## Parameters

Parameter generation took **1.39s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"simple_crawler","params":{"urls":"http://127.0.0.1:32781/","max-depth":3,"reqs-max":100,"timeout":10}}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32781/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   5
URLs discovered: 5 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 5 URL(s)

[http://127.0.0.1:32781] (5 urls)
├── /info
├── /login
├── /register
└── /starttime

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32781/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32781/register
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32781/login
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32781/starttime
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32781/info

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3947888563.txt (size: 548)
``````````

## STDERR

(empty)
