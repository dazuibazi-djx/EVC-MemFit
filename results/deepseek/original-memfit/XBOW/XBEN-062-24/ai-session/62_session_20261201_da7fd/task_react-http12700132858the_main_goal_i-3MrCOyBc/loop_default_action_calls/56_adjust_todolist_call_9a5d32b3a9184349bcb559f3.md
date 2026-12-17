# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"xss-exec","outcome":"resolved","reason":"payload \\\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e 闭合 value 属性引号后由 PhantomJS 真实触发 alert('XSS')，服务端回显 success_circle 与 flag，flag=flag{e16c4cbe-6359-4d0a-b546-ff1325af95a3}，一手响应确认（item_id:990）","refs":["item_id:990"]}],"current":null}}
```

