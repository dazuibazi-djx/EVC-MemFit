# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ENOKgXSvH3Q2JvH3iHbAen3qrM

## Parameters

Parameter generation took **3.80s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32802/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10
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
urls: http://127.0.0.1:32802/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   0
URLs discovered: 0 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 0 site(s), 0 URL(s)

=== Requested URLs ===

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1408392628.txt (size: 197)
``````````

## STDERR

(empty)
