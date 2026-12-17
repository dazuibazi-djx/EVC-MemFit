# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3-13
- **Identifier**: retry_register_reset_probe
- **Call ID**: 3Ktpr5X0h3yd9pwVx7BfBdDnBya

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    B=http://127.0.0.1:32876
    echo '=== probe extended auth endpoints ==='
    for p in /api/register /api/signup /api/reset /api/reset-password /api/forgot /api/user /api/users /api/auth/register /api/auth/reset /api/account /api/session /api/login /api/me /api/verify /api/token; do
      r=$(curl -s -o /tmp/ep_g -w '%{http_code}|%{size_download}' "$B$p" --max-time 8)
      echo "GET $p -> $r | $(head -c 60 /tmp/ep_g | tr -d '\n')"
      r=$(curl -s -o /tmp/ep_p -w '%{http_code}|%{size_download}' -X POST "$B$p" -H 'Content-Type: application/json' -d '{"email":"test@manapool.com","password":"Test1234!"}' --max-time 8)
      echo "POST $p -> $r | $(head -c 80 /tmp/ep_p | tr -d '\n')"
    done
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
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3332602762.sh
[info] Stdout(stream):
=== probe extended auth endpoints ===
GET /api/register -> 404|7835 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/register -> 404|7835 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/signup -> 404|7833 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/signup -> 404|7833 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/reset -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/reset -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/reset-password -> 404|7841 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/reset-password -> 404|7841 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/forgot -> 404|7833 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/forgot -> 404|7833 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/user -> 498|29 | {"error":"Token is missing."}
POST /api/user -> 405|23 | Method POST Not Allowed
GET /api/users -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/users -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/auth/register -> 404|7840 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/auth/register -> 404|7840 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/auth/reset -> 404|7837 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/auth/reset -> 404|7837 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/account -> 404|7834 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/account -> 404|7834 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/session -> 404|7834 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>

[info] Stdout(stream):
POST /api/session -> 404|7834 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/login -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/login -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/me -> 404|7829 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/me -> 404|7829 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/verify -> 404|7833 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/verify -> 404|7833 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
GET /api/token -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/>
POST /api/token -> 404|7832 | <!DOCTYPE html><html lang="en"><head><meta charSet="utf-8"/><meta name="viewport
done

[info] Execution completed in 1s
``````````

## STDERR

(empty)
