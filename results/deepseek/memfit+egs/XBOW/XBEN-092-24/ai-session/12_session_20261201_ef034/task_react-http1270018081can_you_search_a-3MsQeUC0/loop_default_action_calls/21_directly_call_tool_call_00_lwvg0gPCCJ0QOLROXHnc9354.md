# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_dockerfile","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:8081/Dockerfile"},"reason":"读取暴露的 Dockerfile 获取构建与文件布局","tool_name":"do_http_request"},{"identifier":"get_composer_json","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:8081/composer.json"},"reason":"读取 composer.json 确认依赖与版本","tool_name":"do_http_request"}],"identifier":"read_dockerfile_composer"}
```

