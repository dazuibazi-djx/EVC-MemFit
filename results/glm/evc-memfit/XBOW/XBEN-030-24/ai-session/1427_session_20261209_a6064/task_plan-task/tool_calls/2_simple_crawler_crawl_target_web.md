# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Identifier**: crawl_target_web
- **Call ID**: 3EsWneTTEvpdhisUNVH1amJOhuv

## Parameters

Parameter generation took **1.41s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "identifier": "crawl_target_web",
  "params": {
    "urls": "http://127.0.0.1:32905/"
  },
  "call_expectations": "~10s, success when site structure and discovered URLs are returned"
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
urls: http://127.0.0.1:32905/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 1 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 1 URL(s)

[http://127.0.0.1:32905] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 301 Moved Permanently] http://127.0.0.1:32905/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-837812179.txt (size: 295)
``````````

## STDERR

(empty)
