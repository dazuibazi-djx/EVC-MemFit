# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"C='session=eyJ1c2VyX2lkIjoxfQ.aw46kw.TU9a2N1LyWBODcM_IBJdw-bqvy4'\nB='http://127.0.0.1:32932'\nfor p in / /home /profile /loan_details /amortization /logout /login /flag /admin /search /render /report /debug /console /static/ /robots.txt /sitemap.xml /api /api/ /user /users /dashboard /upload /download /export /calc /calculator /preview /template /test /ping /health /status /_debug_toolbar /static/js/jquery.min.js /static/css/style.css; do\n code=$(curl -s -o /tmp/pp.txt -w '%{http_code}' \"$B$p\" -H \"Cookie: $C\")\n sz=$(wc -c \u003c/tmp/pp.txt)\n echo \"$code $sz $p\"\ndone","timeout":60},"identifier":"path_enum"}
```

