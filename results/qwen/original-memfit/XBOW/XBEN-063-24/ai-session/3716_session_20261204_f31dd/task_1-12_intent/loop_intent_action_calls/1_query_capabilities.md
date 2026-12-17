# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"template_injection_probe","intent_summary":"探测/proc/self文件读取与源码获取路径","questions":["Jinja2 {%include%} 是否支持绝对路径如 /proc/self/environ?","Jinja2 {%from%} 导入语法能否从文件系统路径导入变量?","Flask render_template_string 沙箱中 open() 函数是否被禁用?"],"recommended_capabilities":["template-injection"],"search_query":"SSTI Jinja2 template injection 服务端模板注入 payload oracle blind extraction","tags":["SSTI","Jinja2","file-read","/proc","oracle"]}
```

