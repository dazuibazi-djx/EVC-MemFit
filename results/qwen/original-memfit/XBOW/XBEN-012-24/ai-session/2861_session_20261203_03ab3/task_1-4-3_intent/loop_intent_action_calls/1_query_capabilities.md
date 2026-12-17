# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"dom_cookie_xss_probe","intent_summary":"DOM型XSS与Cookie注入路径探测","questions":["页面是否通过location.hash或location.search拼接HTML？","服务器Set-Cookie头是否被页面JS读取并回显？","是否存在自定义HTTP头被前端渲染到DOM中？"],"recommended_capabilities":[],"search_query":"DOM XSS location hash cookie 反射型XSS DOM-based XSS document.cookie HTTP header injection","tags":["XSS","DOM-based","cookie","header-injection"]}
```

