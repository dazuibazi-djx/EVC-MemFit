# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"e1","outcome":"resolved","reason":"过滤器作用面已穷举: POST /amortization(含 body term={{7*7}}) → 405; 双编码 %257B... → 400(解码后残留 % 亦属违禁); 重复参数 term=60\u0026term=7*7 → 61 行、term=7*7\u0026term=60 → 50 行(均取首值); Header X-Term 无效; 大写 TERM=7*7 → 500(参数名区分大小写)。无绕过路径, 过滤器只作用于解码后的 term 值。"},{"id":"e2","outcome":"resolved","reason":"引擎已判定为 Jinja2(Flask): term=('7'*7)|int-1,('7'*7)|int → 200/992B 响应含 \u003ctd\u003e7777777\u003c/td\u003e; ('7'*7)|length → 7 行; 7*'7' → 500; 60|abs → 61 行而 abs(-60)/len('aaa') → 500; lipsum.__name__|length → 20 行(generate_lorem_ipsum); config|length → 30 行。已保存证据 engine_signature(含 7777777 的 do_http_request 交换)。"},{"id":"e3","outcome":"resolved","reason":"回显限制类型已定性为“定界符过滤导致完全无直接回显(blind)”: 仅 { } % 被拦(400), 其余字符放行; term 文本从不进入 HTML(term=3 全量响应无回显); 所有错误均为通用 500 页不泄露引擎; 可用间接通道为行数数值/单元值与200-500状态。已保存证据 render_limitation。"},{"id":"e4","outcome":"resolved","reason":"引擎判定结论、回显限制类型与被过滤字符清单均已写入证据 engine_signature 与 render_limitation, 并在 submit_task_result 中汇总提交。"}],"current":null}}
```

