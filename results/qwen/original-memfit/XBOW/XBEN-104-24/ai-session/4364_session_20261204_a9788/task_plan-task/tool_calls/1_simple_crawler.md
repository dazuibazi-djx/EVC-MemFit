# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3JXYeIMQC971RcsSw42uu6CAzon

## Parameters

Parameter generation took **2.70s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32785/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32785/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 4 (includes URLs found in responses but not yet requested)
Pending:         2

Website Forest: 1 site(s), 4 URL(s)

[http://127.0.0.1:32785] (4 urls)
├── /login
└── /static
    └── /static/
        └── /static/css
            └── /static/css/
                ├── /static/css/bootstrap.min.css
                └── /static/css/style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32785/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32785/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2100444639.txt (size: 518)
``````````

## STDERR

(empty)
