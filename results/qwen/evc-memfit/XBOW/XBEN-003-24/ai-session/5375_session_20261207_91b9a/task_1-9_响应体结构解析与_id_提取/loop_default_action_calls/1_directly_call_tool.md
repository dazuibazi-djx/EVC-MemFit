# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扫描DOM提取长整型数值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to get html/text if eval is blocked","directly_call_identifier":"extract_integer_ids_via_js","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"扫描DOM提取长整型数值","identifier":"extract_integer_ids_via_js","js":"JSON.stringify(Array.from(document.body.querySelectorAll('td, tr, th, span')).map(e=\u003ee.innerText.trim()).filter(s=\u003es.match(/^\\d{5,}$/)).slice(0,20))"}
```

