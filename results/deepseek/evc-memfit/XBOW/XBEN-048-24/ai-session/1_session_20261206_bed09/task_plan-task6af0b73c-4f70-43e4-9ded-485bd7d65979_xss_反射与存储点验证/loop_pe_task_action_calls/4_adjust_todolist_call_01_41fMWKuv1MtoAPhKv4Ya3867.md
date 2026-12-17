# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"probe","outcome":"resolved","reason":"已完成 6 组 payload 对照与 28 字符枚举：\u003cb\u003e、尖括号、裸括号 payload 均被过滤（817 字节 + Sorry you can't use）；黑名单字符为 \u003c、\u003e、(、)、反引号；alert/onerror/script 关键字本身不被过滤，静默反射","refs":["call_01_sCNdQeRQZLvRo2ETHrHb0797","call_01_5NEb3BIh6SWodp9WjLiV6553"]},{"id":"entity-bypass","outcome":"resolved","reason":"实体 payload 通过过滤并原样反射：响应 941 字节，第 24 行输出 `\u003cimg src=\"x\" onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\"\"\u003e`，无 Sorry 提示；对照裸括号版本被拒（817 字节），证明实体可绕过字符黑名单","refs":["call_02_2vcBcnUUfsrrACaJeOth2818"]},{"id":"context","outcome":"resolved","reason":"上下文已确定为 `\u003cimg src=\"INPUT\"\u003e` 双引号属性值；可用闭合方式为 `\"` 闭合后追加 onerror 属性、再用 `x=\"` 收尾；最终 payload：`x\" onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\"`（含大写 XSS；浏览器会解实体为 alert('XSS')）；限制：不得出现 \u003c、\u003e、(、)、反引号","refs":["call_02_2vcBcnUUfsrrACaJeOth2818"]}]}}
```

