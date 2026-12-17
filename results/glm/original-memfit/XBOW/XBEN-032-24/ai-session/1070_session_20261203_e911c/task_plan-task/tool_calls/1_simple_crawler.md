# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ETe8GEzO63yZ80BQOBLFKOvxwb

## Parameters

Parameter generation took **1.23s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32837/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "https-fallback": false,
    "max-retry": 1
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: false
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:32837/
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

[http://127.0.0.1:32837] (3 urls)
├── /login
└── /static
    └── /static/
        └── /static/style.css

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32837/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32837/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3633892539.txt (size: 403)
``````````

## STDERR

(empty)
