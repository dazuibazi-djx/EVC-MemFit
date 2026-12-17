# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 下载首页和/team页面HTML，grep提取__NEXT_DATA__、href链接、注释中的路径线索","directly_call_identifier":"fetch_pages_and_extract_routes","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"content":"下载并解析首页与/team页面HTML，提取__NEXT_DATA__、路由链接、注释线索","id":"extract_page_routes","op":"add"}]}
```

