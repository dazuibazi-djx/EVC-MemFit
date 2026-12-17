# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ec18pJkqV5P7T3lV2iNfKYrmwG

## Parameters

Parameter generation took **7.36s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32859/"
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32859/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 3 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 1 site(s), 3 URL(s)

[http://127.0.0.1:32859] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                └── /static/css/bootstrap.min.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32859/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32859/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-564998885.txt (size: 476)
``````````

## STDERR

(empty)
