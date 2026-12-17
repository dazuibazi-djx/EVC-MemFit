# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s，核心实验：上传含 phpinfo() 的 .jpg；若渲染 HTML 即证明 .htaccess 被忽略、PHP 解析可用，直接 grep flag；若返回 image/jpeg 静态则解析确被禁，转 .user.ini 路径","directly_call_identifier":"confirm_htaccess_ignorable_via_phpinfo_render","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25}}
```

