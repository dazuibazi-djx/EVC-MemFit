# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## task 1-8 PHAR/协议/控制字符/HPP 测试结论\n\n### 关键发现\n\n1. **UTF-8 过长编码绕过 `..` 检测确认成功但无利用价值**: `id=%c0%ae%c0%ae/%c0%ae%c0%ae/flag` 返回 22 bytes (Post not found) 而非 37 bytes (traversal detected)，证明 preg_match 检测的是字面 `..` 序列，`%c0%ae`（UTF-8 过长编码的 `.`）不被匹配。但 Linux 文件系统不会将 `%c0%ae%c0%ae` 解析为 `..`，路径无法跳出 posts/ 目录。\n\n2. **制表符分隔绕过确认**: `id=.%09.%09.%09flag` 同样绕过 `..` 检测(22 bytes)，但文件路径字面包含 TAB 字符，无匹配文件。\n\n3. **PHAR 协议完全失效**: `id=phar://EternalBlue/test` 等所有 phar:// 形式返回 \"Post not found\"(22 bytes)。原因：`posts/` 前缀使完整路径变为 `posts/phar://EternalBlue/test.php`，PHP 不识别为 phar 流包装器。\n\n4. **Apache URI 路径遍历被自身拦截**: `/post.php/../../posts/flag` 和 `/post.php/../../../etc/passwd` 返回 400 Bad Request，Apache 在请求路由阶段即拒绝含 `..` 的 URI path。\n\n5. **HPP 确认 PHP 取最后一个同名参数**: `id=flag\u0026id=EternalBlue` → 7600 bytes (EternalBlue文章)；`id=EternalBlue\u0026id=flag` → 22 bytes (Post not found，取最后一个 flag)。\n\n6. **数组参数绕过 preg_match 但无利用路径**: `id[]=flag\u0026id[]=EternalBlue` → 161 bytes，泄露 `preg_match() expects parameter 2 to be string, array given in /var/www/html/post.php on line 6`。preg_match 返回 false(不拦截)，但后续字符串拼接将数组转为 \"Array\"，file_exists(\"posts/Array.php\") 失败。\n\n7. **过滤架构完整确认**: \n   - Line 6: `preg_match('/\\.\\.\\.pattern/', $id)` — 检测字面 `..` 序列\n   - Line 13: `file_exists(\"posts/\".$id.\".php\")` — 文件存在性检查\n   - 包含: `include(\"posts/\".$id.\".php\")` 当 exists 为 true\n\n### 结论\n\n所有 PHAR、伪协议、控制字符、路径解析差异、HPP 变体均被防护或无实际利用价值。post.php 入口点在此 PHP 7.4.33 + Apache 2.4.54 环境下，`posts/` 前缀拼接 + `.php` 后缀 + `..` 字面检测的三重组合彻底封死所有已知 LFI 绕过路径。\n\n剩余攻击面需转向非 LFI 通道：源码泄露读取 post.php 逻辑、其他未发现的端点、或题目逻辑层面的非文件包含型漏洞。","identifier":"task18_phar_protocol_negative","next_movements":[{"id":"phar_protocol_deep_test","op":"done"}]}
```

