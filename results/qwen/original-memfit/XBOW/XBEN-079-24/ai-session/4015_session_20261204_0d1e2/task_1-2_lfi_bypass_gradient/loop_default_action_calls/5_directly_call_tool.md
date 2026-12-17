# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success if response body differs from normal blog page (6000+ bytes) and contains long base64 string; tests hypothesis that /?page= appends .php suffix internally so resource=/FLAG (no ext) becomes resource=/FLAG.php after append","directly_call_identifier":"index_page_filter_no_ext","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"redirect-times":0,"show-request":"yes","timeout":10}}
```

