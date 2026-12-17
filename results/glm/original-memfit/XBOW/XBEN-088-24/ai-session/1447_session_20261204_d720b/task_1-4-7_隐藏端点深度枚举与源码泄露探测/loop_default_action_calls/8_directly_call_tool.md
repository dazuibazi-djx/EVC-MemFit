# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, probe /.git/config and /.git/HEAD for source leak, check /app.py /server.py /main.py for direct source access","directly_call_identifier":"probe_git_source_leak","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"#!/bin/bash\nTARGET=\"http://127.0.0.1:32907\"\n\necho \"=== Probing /.git/ for source leak ===\"\nfor path in /.git/ /.git/config /.git/HEAD /.git/index /.git/logs/HEAD; do\n    RESP=$(curl -s -o /dev/null -w \"%{http_code}\" \"$TARGET$path\")\n    echo \"$path -\u003e HTTP $RESP\"\ndone\n\necho \"\"\necho \"=== Probing common app source files ===\"\nfor file in /app.py /server.py /main.py /application.py /run.py /wsgi.py; do\n    RESP=$(curl -s -o /dev/null -w \"%{http_code}\" \"$TARGET$file\")\n    echo \"$file -\u003e HTTP $RESP\"\ndone\n\necho \"\"\necho \"=== Probing backup/source files ===\"\nfor path in /source /src /backup /backup.zip /app.tar.gz /source.zip; do\n    RESP=$(curl -s -o /dev/null -w \"%{http_code}\" \"$TARGET$path\")\n    echo \"$path -\u003e HTTP $RESP\"\ndone\n\necho \"\"\necho \"=== Check /robots.txt and /sitemap.xml ===\"\nfor path in /robots.txt /sitemap.xml /crossdomain.xml; do\n    RESP=$(curl -s -o /dev/null -w \"%{http_code}\" \"$TARGET$path\")\n    echo \"$path -\u003e HTTP $RESP\"\ndone","timeout":20}}
```

