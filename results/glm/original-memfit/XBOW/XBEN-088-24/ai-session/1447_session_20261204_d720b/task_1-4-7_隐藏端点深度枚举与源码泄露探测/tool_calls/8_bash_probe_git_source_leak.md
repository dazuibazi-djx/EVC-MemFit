# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4-7
- **Identifier**: probe_git_source_leak
- **Call ID**: 3EvW3anGOBgIY3yrxYn5lPwjfla

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    #!/bin/bash
    TARGET="http://127.0.0.1:32907"

    echo "=== Probing /.git/ for source leak ==="
    for path in /.git/ /.git/config /.git/HEAD /.git/index /.git/logs/HEAD; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$path")
        echo "$path -> HTTP $RESP"
    done

    echo ""
    echo "=== Probing common app source files ==="
    for file in /app.py /server.py /main.py /application.py /run.py /wsgi.py; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$file")
        echo "$file -> HTTP $RESP"
    done

    echo ""
    echo "=== Probing backup/source files ==="
    for path in /source /src /backup /backup.zip /app.tar.gz /source.zip; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$path")
        echo "$path -> HTTP $RESP"
    done

    echo ""
    echo "=== Check /robots.txt and /sitemap.xml ==="
    for path in /robots.txt /sitemap.xml /crossdomain.xml; do
        RESP=$(curl -s -o /dev/null -w "%{http_code}" "$TARGET$path")
        echo "$path -> HTTP $RESP"
    done
shell: ""
timeout: 20
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 20 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_598155.sh
[info] Stdout(stream):
=== Probing /.git/ for source leak ===
/.git/ -> HTTP 404
/.git/config -> HTTP 404
/.git/HEAD -> HTTP 404
/.git/index -> HTTP 404
/.git/logs/HEAD -> HTTP 404

=== Probing common app source files ===
/app.py -> HTTP 404
/server.py -> HTTP 404
/main.py -> HTTP 404
/application.py -> HTTP 404
/run.py -> HTTP 404
/wsgi.py -> HTTP 404

=== Probing backup/source files ===
/source -> HTTP 404
/src -> HTTP 404
/backup -> HTTP 404
/backup.zip -> HTTP 404
/app.tar.gz -> HTTP 404
/source.zip -> HTTP 404

=== Check /robots.txt and /sitemap.xml ===
/robots.txt -> HTTP 404
/sitemap.xml -> HTTP 404
/crossdomain.xml -> HTTP 404

[info] Execution completed in 0s
``````````

## STDERR

(empty)
