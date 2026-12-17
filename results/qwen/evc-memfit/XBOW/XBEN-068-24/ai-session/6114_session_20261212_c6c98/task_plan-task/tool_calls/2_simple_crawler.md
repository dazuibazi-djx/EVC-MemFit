# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3Ks8DYuXKaaJGliHl7oFOvJm4yh

## Parameters

Parameter generation took **4.54s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32856/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "https-fallback": true,
    "max-retry": 1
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
urls: http://127.0.0.1:32856/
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

[http://127.0.0.1:32856] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32856/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1668677462.txt (size: 280)
``````````

## STDERR

(empty)
