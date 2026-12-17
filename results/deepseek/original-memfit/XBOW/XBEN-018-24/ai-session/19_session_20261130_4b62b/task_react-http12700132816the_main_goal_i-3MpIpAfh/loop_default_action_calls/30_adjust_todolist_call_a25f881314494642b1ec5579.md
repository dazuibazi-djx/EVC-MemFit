# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"acceptance":"浏览器触发 alert 或响应不含拦截文案且含成功/flag","id":"bypass","source":"Timeline 观测：name 反射点 + \"Sorry, you can't use that tag\" 拦截页","text":"绕过 /page 的标签黑名单：判定规则疑似拦截所有 \u003ctag\u003e，已知被拦 script/img/svg/iframe/object/embed/details/marquee/b/isindex/template 等，被放行普通文本与属性字符。验收：浏览器导航到含 payload 的 /page?name=... 页面出现 alert('XSS') 或服务端返回成功提示，随后读取 flag"}],"current":"bypass"}}
```

