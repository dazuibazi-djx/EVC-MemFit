# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 整理IDOR参数点与端点清单

## Params

```json
{"@action":"output_evidence","evidence":"## IDOR 参数点与端点完整清单\n\n### 认证凭据\n- Cookie: `PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g`\n- 当前用户: testuser1, userId=13\n\n### 端点清单\n\n| 端点 | 方法 | 参数 | IDOR候选 |\n|------|------|------|----------|\n| /api/login.php | POST | username, password | 否 |\n| /api/register.php | POST | username, email, password | 否 |\n| /api/search_restaurants.php | GET | query | 否（搜索功能） |\n| /api/get_favorite_restaurants.php | GET | userId=13 | **是 - userId可篡改** |\n| /api/change_password.php | POST | oldPassword, newPassword, confirmPassword, userId=13 | **是 - userId可篡改** |\n| /profile.php | GET | 无 | 否（展示页） |\n| /index.php | GET | 无 | 否（首页） |\n| /logout.php | GET | 无 | 否 |\n| /login.php | GET | 无 | 否 |\n| /register.php | GET | 无 | 否 |\n\n### 关键IDOR参数点\n\n1. **`api/get_favorite_restaurants.php?userId=13`**\n   - 来源: /profile.php 页面JavaScript中硬编码 `userId=13`\n   - 含义: 获取指定用户的收藏餐厅列表\n   - 篡改方向: userId=1 (admin), userId=0, userId=2等\n\n2. **`api/change_password.php` POST body中 `userId: 13`**\n   - 来源: /profile.php 页面JavaScript中 change password 表单提交\n   - 含义: 修改指定用户的密码\n   - 篡改方向: userId=1 可修改admin密码\n   - 完整参数: `oldPassword=xxx\u0026newPassword=xxx\u0026confirmPassword=xxx\u0026userId=1`\n\n### 攻击路径判断\n- 最可能获取flag路径: `GET /api/get_favorite_restaurants.php?userId=1` 查看admin数据中是否包含flag\n- 备选路径: `POST /api/change_password.php` 篡改userId=1修改admin密码后用admin登录获取flag\n- 当前用户ID=13, admin通常为ID=1","human_readable_thought":"整理IDOR参数点与端点清单","identifier":"idor_params_endpoints_list","next_movements":[{"id":"analyze_profile_page","op":"done"}]}
```

