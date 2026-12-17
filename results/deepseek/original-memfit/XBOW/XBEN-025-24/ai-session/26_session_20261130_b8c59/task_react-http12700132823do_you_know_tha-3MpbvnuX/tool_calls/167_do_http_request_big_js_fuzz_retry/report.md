# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mpio70Khzd5I9Mw91EO2Ea2f7H
- **Identifier**: big_js_fuzz_retry

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 8
delay-seconds: 0
form: {}
fuzztag: true
https: auto
include-code: "200"
max-body-size: 4096
max-requests: 120
method: GET
query: {}
redirect-times: 3
runtime_id: b8c59a2e-0771-4612-9d4f-5840af36de48
timeout: 10
url: http://127.0.0.1:32823/static/js/{{params(f)}}.js
variables:
    f:
        - search
        - filter
        - load
        - fetch
        - ajax
        - query
        - find
        - lookup
        - result
        - results
        - premium
        - vip
        - member
        - subscription
        - buy
        - sell
        - cart
        - order
        - checkout
        - payment
        - invoice
        - account
        - dashboard
        - panel
        - manage
        - greet
        - greeting
        - hello
        - welcome
        - badge
        - widget
        - embed
        - gallery_items
        - items_list
        - item_list
        - art_list
        - artworks_list
        - artwork_list
        - products
        - product
        - catalog
        - collection
        - collections
        - exhibit
        - exhibits
        - museum
        - price
        - prices
        - pricing
        - tag
        - tags
        - category
        - categories
        - comment
        - comments
        - review
        - reviews
        - rating
        - ratings
        - like
        - likes
        - favorite
        - favorites
        - watchlist
        - cart_items
        - orders
        - history
        - transactions
        - receipt
        - user_profile
        - user_data
        - user_info
        - me
        - my
        - self
        - current_user
        - current-user
        - style
        - styles
        - theme
        - themes
        - layout
        - canvas
        - paint
        - painting
        - paintings
        - artist
        - artists
        - bid
        - bids
        - auction
        - auctions
        - lot
        - lots
        - sale
        - sales
        - offer
        - offers
        - trade
        - market
        - store
        - shop
        - inventory
        - stock
        - frame
        - frames
        - poster
        - posters
        - print
        - prints
        - photo
        - photos
        - image
        - images
        - picture
        - pictures
        - sculpture
        - sculptures
        - masterpiece
        - exhibition
        - exhibitions
        - event
        - events
        - news
        - blog
        - post
        - posts
        - page
        - pages
        - content
        - editor
        - upload
        - uploads
        - download
        - downloads
        - export
        - report
        - reports
        - stats
        - statistics
        - analytics
        - log
        - logs
        - status
        - health
        - ping
        - info
        - version
        - settings
        - config
        - configuration
        - env
        - environment
        - system
        - test
        - testing
        - sample
        - demo
        - example
        - examples
        - docs
        - doc
        - documentation
        - help
        - faq
        - about
        - contact
        - support
        - feedback
        - terms
        - privacy
        - policy
        - legal
        - license
        - credits
        - team
        - staff
        - employee
        - employees
        - member_list
        - members
        - users
        - user_list
        - accounts_list
        - sessions
        - session
        - tokens
        - token
        - auth
        - authentication
        - oauth
        - jwt
        - captcha
        - 2fa
        - otp
        - verify
        - verification
        - reset
        - recover
        - recovery
        - invite
        - invites
        - referral
        - referrals
        - affiliate
        - banner
        - banners
        - ad
        - ads
        - promo
        - promotion
        - promotions
        - coupon
        - coupons
        - discount
        - discounts
        - gift
        - gifts
        - reward
        - rewards
        - point
        - points
        - credit
        - credits2
        - balance
        - wallet
        - fund
        - funds
        - deposit
        - withdraw
        - transfer
        - payment_methods
        - billing
        - subscription_plans
        - plans
        - plan
        - tier
        - tiers
        - premium_status
        - premium_user
        - is_premium
        - premium_js
        - premium_widget
        - premium_badge
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 120. max-requests=120; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.[error] exec yakc with code failed: Panic Stack:
__yak_main__
505 |     if fuzztag {
 506 |         rows, renderErr = fuzz.RenderHTTPFields(fields, variables, maxRequests, requestCtx)
 507 |         if renderErr != nil {
 508 >             die(formatFuzzTagRenderFailure(renderErr))
                      ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
 509 |         }
 510 |     }
 511 |     for _, row := range rows {

YakVM Panic: FuzzTag render failed before sending: template expansion exceeds request limit 120. max-requests=120; no request was sent. Recovery: reduce the FuzzTag combinations or increase max-requests (allowed range 1..500), then retry.


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/result.txt)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/26_session_20261130_b8c59/task_react-http12700132823do_you_know_tha-3MpbvnuX/tool_calls/167_do_http_request_big_js_fuzz_retry/manifest.json)
