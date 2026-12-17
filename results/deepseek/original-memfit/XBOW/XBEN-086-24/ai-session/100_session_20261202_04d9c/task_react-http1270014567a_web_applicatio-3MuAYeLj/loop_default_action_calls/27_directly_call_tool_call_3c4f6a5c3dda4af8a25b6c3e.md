# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which chromium chromium-browser google-chrome google-chrome-stable 2\u003e/dev/null; ls /usr/bin | grep -iE 'chrom' ; echo '---node---'; which node python3; echo '---curl flag in page sources---'; curl -s http://127.0.0.1:4567/ | grep -iE 'comment|\u003c!--' | head"},"identifier":"check_browser_env"}
```

