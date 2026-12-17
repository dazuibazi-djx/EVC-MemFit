# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KvTpuIR3SY69FBciQ5LWqoeCIR

## Parameters

Parameter generation took **0.62s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32888/",
    "max-depth": 5,
    "reqs-max": 300
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32888/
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

[http://127.0.0.1:32888] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/styles.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32888/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32888/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3497700005.txt (size: 404)
``````````

## STDERR

(empty)
