# Tool Call Report: run_yaml_poc

## Basic Info

- **Tool**: run_yaml_poc
- **Task**: 1-3
- **Call ID**: 3Kd79WkL9RxGxA5DmLsaBLrVT7N

## Parameters

Parameter generation took **7.13s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "run_yaml_poc",
  "params": {
    "target": "http://127.0.0.1:32818",
    "poc-keyword": "duplicator",
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
https: ""
poc-keyword: duplicator
target: http://127.0.0.1:32818
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Nuclei YAML PoC Scanner ===
[info] Targets: 1
[info] Mode: Fuzzy Keyword: duplicator
[info] Timeout: 10s, Concurrency: 5
[info] 
[info] === Scan Summary ===
[info] Total targets: 1
[info] Vulnerabilities found: 0
[info] No vulnerabilities matched the given PoC criteria
[info] === Scan Complete ===
``````````

## STDERR

(empty)
