# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Kl0Uqt6Jo8zBMGwWZRuwMRS3hI

## Parameters

Parameter generation took **2.74s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32830/",
    "reqs-max": 50,
    "max-depth": 3,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 50
timeout: 10
urls: http://127.0.0.1:32830/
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

[http://127.0.0.1:32830] (3 urls)
├── /ping
└── /static
    └── /static/
        └── /static/styles.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32830/
[GET] [HTTP/1.1 405 METHOD NOT ALLOWED] http://127.0.0.1:32830/ping

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3570257717.txt (size: 418)
``````````

## STDERR

(empty)
