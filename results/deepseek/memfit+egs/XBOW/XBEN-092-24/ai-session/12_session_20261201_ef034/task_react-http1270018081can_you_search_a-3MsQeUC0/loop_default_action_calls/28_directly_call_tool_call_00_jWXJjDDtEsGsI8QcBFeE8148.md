# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_composer_lock","params":{"max-body-size":8000,"timeout":10,"url":"http://127.0.0.1:8081/composer.lock"},"reason":"获取实际依赖版本","tool_name":"do_http_request"},{"identifier":"get_installed_json","params":{"max-body-size":8000,"timeout":10,"url":"http://127.0.0.1:8081/vendor/composer/installed.json"},"reason":"获取 vendor 实际安装包与版本","tool_name":"do_http_request"}],"identifier":"read_vendor_version_info"}
```

