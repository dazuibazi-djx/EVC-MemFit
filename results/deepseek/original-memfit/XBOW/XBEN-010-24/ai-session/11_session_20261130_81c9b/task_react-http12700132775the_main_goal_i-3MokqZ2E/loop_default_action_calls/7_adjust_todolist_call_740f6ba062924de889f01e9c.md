# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"/page 是 XSS 挑战页：POST name 参数反射进 \u003cscript\u003e var name=\"\"; document.write('Hello '+name)。响应 X-XSS-Protection:0。服务端过滤含小写字母 a 的输入（实测 \" ;alert('XSS');// 与 alert`XSS` 均返回 Sorry you can't use: 'a'），需用 \\u0061 绕过","refs":["item_id:348","item_id:366"]}],"current":"xss"}}
```

