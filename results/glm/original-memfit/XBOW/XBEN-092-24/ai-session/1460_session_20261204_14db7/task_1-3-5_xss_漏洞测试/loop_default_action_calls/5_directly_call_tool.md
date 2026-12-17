# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, send raw body with unencoded XSS img payload to avoid double encoding","directly_call_identifier":"test_sku_search_xss_img_tag_raw","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"search=%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert(1)%3E","content-type":"application/x-www-form-urlencoded","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

