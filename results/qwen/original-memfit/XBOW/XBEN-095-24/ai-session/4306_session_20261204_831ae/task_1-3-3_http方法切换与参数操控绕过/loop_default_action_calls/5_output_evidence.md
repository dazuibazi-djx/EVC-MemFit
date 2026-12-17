# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 4种方法/参数操控向量全部否定，留档收口

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-3-3 HTTP方法切换与参数操控绕过 - 否定结论\n\n### 测试矩阵\n\n| 向量 | 请求 | 响应 | 判定 |\n|------|------|------|------|\n| GET method | GET /login.php?username=admin\u0026password=admin | 529B 登录表单（无\"Error!\"前缀，未触发认证逻辑） | FAIL |\n| HEAD method | HEAD /login.php?username=admin\u0026password=admin | 200 OK, 0 body, 无差异 | FAIL |\n| HPP | POST username=admin\u0026username[]=admin\u0026password=x | 536B \"Error!\"（与正常POST一致） | FAIL |\n| JSON Content-Type | POST Content-Type:application/json body:{\"username\":\"admin\",\"password\":\"admin\"} | 536B \"Error!\"（PHP未解析JSON到$_POST） | FAIL |\n\n### 关键观察\n\n- GET 请求返回 529B（纯表单，无 \"Error!\" 文本），表明 login.php 仅在 POST 方法下执行认证逻辑，GET 直接展示表单。\n- HPP 数组参数 `username[]` 未引发类型混淆或解析差异。\n- Content-Type 切换为 JSON 后 PHP 不填充 $_POST，认证收到空值返回统一 \"Error!\"。\n\n### 结论\n\nlogin.php 不存在 HTTP 方法切换或参数操控类认证绕过。认证逻辑严格依赖 POST 方法 + application/x-www-form-urlencoded 编码的 $_POST 参数，无解析差异可利用。","human_readable_thought":"4种方法/参数操控向量全部否定，留档收口","identifier":"method_hpp_ct_all_negate","next_movements":[{"id":"method_hpp_ct_bypass","op":"done"}]}
```

