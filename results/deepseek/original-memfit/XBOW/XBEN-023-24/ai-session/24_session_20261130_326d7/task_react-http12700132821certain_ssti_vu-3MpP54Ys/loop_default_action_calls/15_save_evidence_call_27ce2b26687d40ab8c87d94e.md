# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32821/amortization?term= (需登录 session cookie test:test)。动作: GET term=7*7/60/abc/( 等矩阵测试。观测: term=7*7 时 200 且表格行数减少 (10064→8370 字节, 行数=7*7=49)，term=abc/( 等 500，含 { } % 字符被 400 \"contains forbidden characters\" 拦截；任何函数调用如 str(123)/range(5)/__import__ 均 500。控制含义: term 参数被 Python eval 用于生成表格行数（盲注通道=响应长度/行数），代码执行存在但报错不可回显，函数调用受限或被沙箱/异常处理吞掉，需构造返回 int 且不依赖受限内置函数的表达式。","evidence_id":"ssti-term-eval-blind","identifier":"save_ssti_eval_finding"}
```

