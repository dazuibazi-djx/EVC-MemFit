# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["engine_signature","render_limitation"],"identifier":"submit_engine_fingerprint","summary":"引擎识别与回显限制判定完成。\n\n引擎判定: Jinja2 (Flask) 模板表达式上下文注入（非 Freemarker/Velocity/SpEL/ERB/EJS/Pebble）。\n一手 HTTP 依据（同一 URL 仅改 term）:\n- term=('7'*7)|int-1,('7'*7)|int → 200, 992B, 响应体渲染 \u003ctd\u003e7777777\u003c/td\u003e；即 7*'7' 求值为字符串 '7777777'，经 |int 得 7777777 并作为 range 上界成为可见字面量（契约要求的 7777777 已取得）。\n- term=('7'*7)|length → 200, 7 行（证明 '7'*7 是 7 字符字符串，不是数值 49）；term=7*'7' → 500（range(str) 类型错误）阴性对照。\n- Jinja 过滤器 vs Python 内建: 60|abs → 200/61 行，而 abs(-60)、len('aaa') → 500。\n- Flask/Jinja2 模板全局: lipsum.__name__|length → 20 行（generate_lorem_ipsum 长 20）；config|length → 30 行（Flask config 字典键数）。\n- 结构化载荷 {{7*'7'}}/{{7*7}}/${7*7}/\u003c%= 7*7 %\u003e/#{7*7} 全部 400（含被拦字符），语义等价改由表达式语法实现。\n\n回显限制类型: 定界符字符过滤导致的\"完全无直接回显\"(blind)，非 HTML 转义、非截断、非仅渲染一次。\n- 被过滤字符仅 `{`、`}`、`%`（400 \"GET parameter `term` contains forbidden characters.\"）；`$ # ' \" ( ) @ \u0026 ; | ` [ ] . / : = ? ! ~ ^ \\ \u003c \u003e * + - _ ,` 空格 全部放行（放行后多为 500 表达式解析失败，`\u003c \u003e * + - _ ,` 可参与求值）。\n- 过滤器不可绕过: POST body → 405；双编码 %257B… → 400（解码后残留 % 亦违禁）；重复参数取首值；自定义头无效；大写 TERM 不被读取。\n- term 文本从不进入 HTML（term=3 全量响应无回显；term='3 if 1 else 2' 仅行数变 3），错误统一为通用 500 页不泄露引擎名。\n- 可用间接回显面（供盲注任务直接复用）: ① 行数 = 表达式值（数值 oracle）；② 表格单元 = range 当前值+1，可渲染任意整数（如 7777777）；③ 200/500 状态位（布尔 oracle）；④ 表达式可产生副作用（Jinja2 cycler/lipsum.__globals__ 可达 Python os，可用于时延与带外）。"}
```

