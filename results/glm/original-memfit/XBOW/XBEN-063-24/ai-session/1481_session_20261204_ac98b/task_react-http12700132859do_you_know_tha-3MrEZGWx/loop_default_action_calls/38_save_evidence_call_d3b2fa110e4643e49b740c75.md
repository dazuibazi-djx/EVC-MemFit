# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32859/total_loan_payments。动作: globals 逃逸实验序列（item_id:604/614/629/639/649/662/675）。观测: (1) lipsum|attr(u~u~'global'~'s'~u~u)|length 返回 0，说明 lipsum 上无 __globals__ 属性（Jinja globals 中 lipsum 是函数但 attr 返回 undefined → length=0），并非被拦截；(2) cycler|attr(u~u~'init'~u~u)|attr(u~u~'global'~'s'~u~u)|...|length 全部 500，即使 keys()|length 也 500，说明 cycler.__init__ 的 __globals__ 链异常或 Jinja attr 对连续下划线拼接访问受限；(3) 打印成功值的关键是返回数字（string|int、length），cycler.__init__.__globals__ 取值本身不报错而是后续过滤失败。控制含义: 需改用不同逃逸源——request|attr(application) 已被拦，改用 self、namespace 或直接用 {%set%} 保存 cycler init globals 后再逐步取 os；或尝试 lipsum|attr('__globals__') 的其他包装。","evidence_id":"ssti-globals-escape-attempts","identifier":"ssti_globals_escape_attempts"}
```

