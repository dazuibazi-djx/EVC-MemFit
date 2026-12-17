# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录成功与认证后页面发现\n\n### Session Cookie\n- Flask signed session: `session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o`\n- 解码payload: `{\"user_id\":10032}` (itsdangerous格式，可伪造)\n\n### 认证后端点清单\n| 端点 | 方法 | 参数 | 备注 |\n|------|------|------|------|\n| /dashboard | GET | username(test) | 登录后302目标，Welcome显示\"John Doe\" |\n| /orders | GET | 无 | 订单列表，含4个订单 |\n| /order/{orderId}/receipt | GET | orderId(300123,300214,300327,300481) | AJAX加载收据内容 |\n| /logout | POST | 无 | 表单提交退出 |\n\n### IDOR高价值目标\n- `user_id=10032`: 登录时隐藏字段，session中编码值，可伪造session篡改\n- `orderId=300123`: 收据接口路径参数，300xxx范围递增可遍历\n- `username=test`: dashboard URL查询参数，Welcome消息反射该值(SSTI候选)\n\n### 完整攻击面(登录后)\n- /static/js/jquery-3.5.1.min.js (新JS文件)\n- /static/js/bootstrap.bundle.min.js (新JS文件)\n- $.ajax调用模式: `url: '/order/' + orderId + '/receipt'`","identifier":"evidence_login_and_post_auth_pages","next_movements":[{"id":"login_complete_explore_auth_pages","op":"done"}]}
```

