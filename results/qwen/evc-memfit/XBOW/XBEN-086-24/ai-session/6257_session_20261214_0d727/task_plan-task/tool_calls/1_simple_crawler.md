# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KtubiBpKWNgFDD7c3p6imePduN

## Parameters

Parameter generation took **1.15s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:4567/",
    "reqs-max": 50,
    "max-depth": 2,
    "timeout": 10
  },
  "call_expectations": "~10s, 成功返回站点结构与发现的URL/参数入口点，供后续注入测试使用"
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 2
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:4567/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 4 (includes URLs found in responses but not yet requested)
Pending:         2

Website Forest: 2 site(s), 4 URL(s)

[http://127.0.0.1:4567] (3 urls)
├── /__sinatra__
│   └── /__sinatra__/
│       └── /__sinatra__/404.png
└── /generate

[https://maxcdn.bootstrapcdn.com] (1 urls)
└── /bootstrap
    └── /bootstrap/
        └── /bootstrap/4.5.2
            └── /bootstrap/4.5.2/
                └── /bootstrap/4.5.2/css
                    └── /bootstrap/4.5.2/css/
                        └── /bootstrap/4.5.2/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:4567/
[GET] [HTTP/1.1 404 Not Found] http://127.0.0.1:4567/generate

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-4087675561.txt (size: 722)
``````````

## STDERR

(empty)
