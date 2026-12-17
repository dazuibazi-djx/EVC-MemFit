# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, get HTML response of /page/ trailing slash variant","directly_call_identifier":"http_get_page_slash","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32833/page/"},"next_movements":[{"id":"http_get_page","op":"doing"},{"id":"http_get_page","op":"done"},{"id":"http_get_page_slash","op":"doing"}]}
```

