# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"ssti_include_global_probe","intent_summary":"探测Jinja2模板include与隐式全局变量攻击面","questions":["Jinja2 {%include%} 在过滤环境下是否可读取应用模板文件","Jinja2 隐式全局变量（url_for, lipsum等）是否可通过 %(x)s 格式访问","{%from%} 导入 macro 是否能提供属性访问能力"],"recommended_capabilities":[],"search_query":"SSTI 模板注入 include 全局变量 Jinja2 template injection include globals","tags":["ssti","jinja2","template-injection","include","globals"]}
```

