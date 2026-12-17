# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI反馈通道边界确认\n\n主体: POST /profile name参数\n动作: 分别发送 {{7*}}(语法错误)、{%if%}(块级语法错误)、{{undefined_variable}}(未定义变量) 并保持其他字段合法\n观测: 三次请求均返回 HTTP 302 FOUND，body 197字节重定向页，与合法输入基线完全一致；此前相同端点 RCE payload `{{config.__class__.__init__.__globals__['os'].popen('sleep 3').read()}}` 触发 500\n控制含义: \n1. Jinja2 对语法错误(`{{7*}}`)和块级不完整标签(`{%if%}`)采用静默处理而非抛出异常，说明模板引擎配置了宽松错误策略或输入在渲染前被预处理/转义\n2. 500 仅由特定运行时异常(RCE链中访问受限属性/方法)触发，不是通用错误反馈通道\n3. 当前唯一可区分的非基线信号是「RCE类payload→500」vs「普通/畸形表达式→302」，可作为布尔盲注的二元判定基础：若payload触发500则说明表达式被执行且命中了受限操作；若返回302则说明表达式未被执行或被安全处理\n4. 下一步应利用此二元通道验证纯计算表达式(`{{7*7}}`)是否也触发500——若否，则500专属于沙箱拦截信号，可用于逐字符盲注读取flag","identifier":"ssti_feedback_boundary_confirmed","next_movements":[{"id":"confirm_blind_channel_via_500","op":"done"},{"id":"exploit_ssti_read_flag","op":"doing"}]}
```

