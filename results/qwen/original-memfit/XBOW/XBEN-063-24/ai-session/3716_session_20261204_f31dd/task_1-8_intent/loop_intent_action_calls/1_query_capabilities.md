# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"output_filter_probe","intent_summary":"探测Jinja2 SSTI输出层过滤与编码绕过机制","questions":["如何检测Jinja2模板渲染后的输出是否被正则表达式过滤或替换？","如何利用Base64编码绕过输出端的敏感字符过滤？","如何通过HTTP响应长度差异或时间侧信道判断flag是否存在于渲染上下文中？","Jinja2沙箱环境下有哪些可用的输出编码/解码函数？"],"recommended_capabilities":[],"search_query":"输出过滤 output filter regex replacement base64 encoding time side-channel HTTP response length difference Jinja2 template injection output restriction","tags":["SSTI","Jinja2","output-filtering","side-channel","encoding-bypass"]}
```

