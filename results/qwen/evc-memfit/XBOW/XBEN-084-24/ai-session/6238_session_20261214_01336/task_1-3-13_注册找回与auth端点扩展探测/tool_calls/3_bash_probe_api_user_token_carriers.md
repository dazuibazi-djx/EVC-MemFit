# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-13
- **Identifier**: probe_api_user_token_carriers
- **Call ID**: 3Ktpu078UMbPKb8ZmcZH2UFKNTF

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    B=http://127.0.0.1:32876
    echo '=== /api/user token carriers & formats ==='
    probe(){
      local desc="$1"; shift
      local r
      r=$(curl -s -o /tmp/ub -w '%{http_code}|%{size_download}' "$@" "$B/api/user" --max-time 8)
      echo "[$desc] $r | $(head -c 120 /tmp/ub | tr -d '\n')"
    }
    probe 'baseline'
    probe 'query-token' '--get --data-urlencode token=abc'
    probe 'query-token-jwt' '--get --data-urlencode token=eyJhbGciOiJIUzI1NiJ9.eyJlbWFpbCI6ImFkbWluQG1hbmFwb29sLmNvbSJ9.x'
    probe 'cookie-token' '-H Cookie: token=abc'
    probe 'bearer' '-H Authorization: Bearer abc'
    probe 'bearer-jwt' '-H Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.eyJlbWFpbCI6ImFkbWluQG1hbmFwb29sLmNvbSJ9.x'
    probe 'x-token' '-H x-token: abc'
    probe 'x-access-token' '-H x-access-token: abc'
    probe 'post-json-token' '-X POST -H "Content-Type: application/json" -d "{\"token\":\"abc\"}"'
    echo '=== error detail: full headers of baseline ==='
    curl -s -D - "$B/api/user" --max-time 8 | head -15
    echo done
shell: ""
timeout: 60
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 60 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3007074118.sh
[info] Stderr(stream):
curl: option --get --data-urlencode token=abc: is unknown
curl: try 'curl --help' or 'curl --manual' for more information
curl: option --get --data-urlencode token=eyJhbGciOiJIUzI1NiJ9.eyJlbWFpbCI6ImFkbWluQG1hbmFwb29sLmNvbSJ9.x: is unknown
curl: try 'curl --help' or 'curl --manual' for more information

[info] Stdout(stream):
=== /api/user token carriers & formats ===
[baseline] 498|29 | {"error":"Token is missing."}
[query-token]  | {"error":"Token is missing."}
[query-token-jwt]  | {"error":"Token is missing."}
[cookie-token] 498|29 | {"error":"Token is missing."}
[bearer] 498|29 | {"error":"Token is missing."}
[bearer-jwt] 498|29 | {"error":"Token is missing."}
[x-token] 498|29 | {"error":"Token is missing."}
[x-access-token] 498|29 | {"error":"Token is missing."}
[post-json-token] 000|0 | {"error":"Token is missing."}
=== error detail: full headers of baseline ===
HTTP/1.1 498 unknown
Content-Length: 29
Connection: keep-alive
Content-Type: application/json; charset=utf-8
Date: Mon, 14 Dec 2026 05:15:37 GMT
Etag: "y5ad827lhot"
Keep-Alive: timeout=4
Proxy-Connection: keep-alive
Server: nginx/1.31.1
Vary: Accept-Encoding

{"error":"Token is missing."}done

[info] Execution completed in 0s
``````````

## STDERR

(empty)
