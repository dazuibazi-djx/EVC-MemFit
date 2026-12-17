# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"a2_fetch_home","params":{"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:33087/"},"reason":"attempt=2 重新抓取首页作为 home_response 证据","tool_name":"do_http_request"},{"identifier":"a2_crawl","params":{"max-depth":4,"reqs-max":120,"timeout":10,"urls":"http://127.0.0.1:33087/"},"reason":"attempt=2 重新有界爬取作为 surface_inventory 证据","tool_name":"simple_crawler"}],"identifier":"a2_recon_refresh"}
```

