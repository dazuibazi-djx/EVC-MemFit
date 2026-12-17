# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: 

## Params

```json
{"@action":"finalize_enrichment","identifier":"flag_extraction_session_check","intent_summary":"XSS触发后多途径Flag提取与会话态检查","questions":["flag是否通过Cookie下发？","flag是否隐藏在响应体注释或隐藏字段中？","是否存在/flag等隐藏路径？"],"recommended_capabilities":["do_http_request","use_browser"],"tags":["xss","flag-extraction","cookie-check","response-analysis","ctf"]}
```

