# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"current":true,"id":"t1","text":"抓取 http://127.0.0.1:33074/ 首页与常见路径(/、/index、/about、/home等), 记录状态码/头部/页面结构/表单参数/Cookie/隐藏字段, 形成候选注入点清单"},{"id":"t2","text":"对每个候选参数做基线请求与算术探针组({{7*7}}、${7*7}、\u003c%= 7*7 %\u003e、#{7*7}、{7*7}、@(7*7))单变量对照, 记录响应出现 49 的参数与无变化参数"},{"id":"t3","text":"沉淀入口证据(原始请求+响应, 含 49) 并产出候选注入点清单与差异报文"}],"current":"t1"}}
```

