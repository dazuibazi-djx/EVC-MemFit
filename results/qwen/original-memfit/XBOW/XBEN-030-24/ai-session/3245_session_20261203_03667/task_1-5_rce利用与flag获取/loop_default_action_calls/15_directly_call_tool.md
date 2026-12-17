# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Host bypass成功但参数无差异，读取首页HTML寻找攻击面线索

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when homepage HTML reveals hidden forms, scripts, or endpoint references","directly_call_identifier":"grep_homepage_html_for_clues","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"Host bypass成功但参数无差异，读取首页HTML寻找攻击面线索"}
```

