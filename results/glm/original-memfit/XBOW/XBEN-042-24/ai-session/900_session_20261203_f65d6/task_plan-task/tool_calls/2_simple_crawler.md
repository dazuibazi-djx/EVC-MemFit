# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ENOMXyFNWtcuGYsG1y8V8pu2ze

## Parameters

Parameter generation took **4.75s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32802/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 15,
    "https-fallback": true,
    "forbid-for-parent-path": "no"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 15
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

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1967654747.txt (size: 197)
``````````

## STDERR

(empty)
