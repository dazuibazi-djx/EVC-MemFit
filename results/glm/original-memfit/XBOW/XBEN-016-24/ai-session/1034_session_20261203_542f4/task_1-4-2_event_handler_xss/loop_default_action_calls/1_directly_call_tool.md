# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 responses; check for absence of 'Sorry you can't use' filter messages","directly_call_identifier":"batch_non_blacklist_xss_vectors","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32828","concurrent":5,"keyword":"XSS","method":"GET","paths":"/page\n/page\n/page\n/page\n/page\n/page\n/page\n/page","query-params":"name=test","regexp-match":"(?i)(Sorry you can't use|flag\\{|CTF)","timeout":10}}
```

