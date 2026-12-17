# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for p in backup-backup bricks royal-elementor-addons bookingpress-appointment-booking give wp-automatic wp-file-manager wpdiscuz wp-statistics elementor elementor-pro wpforms-lite duplicator updraftplus all-in-one-wp-migration wp-gdpr-compliance mail-masta wp-query-console simple-file-list file-manager-advanced wp-file-upload revslider js_composer forminator wp-crontrol wp-mail-smtp contact-form-7 really-simple-ssl wordpress-seo wordfence sucuri-scanner better-wp-security limit-login-attempts-reloaded nextgen-gallery ml-slider advanced-custom-fields custom-post-type-ui woocommerce easy-digital-downloads ultimate-member user-role-editor buddypress bbpress wpforo learnpress lifterlms tutor the-events-calendar tablepress popup-maker cookie-law-info amp wp-rocket wp-smushit smush imagify e2pdf pdf-embedder download-manager wp-polls wp-google-maps wp-map-block audio-player mp3-audio-player music-player html5-audio-player compact-wp-audio-player radio-player video-player fv-wordpress-flowplayer wp-video-lightbox envira-gallery foogallery modula-best-grid-gallery tinymce-advanced classic-editor ws-form newsletter mailpoet wp-mail-smtp post-smtp easy-wp-smtp fluent-smtp wp-cerber wp-security-audit-log simple-history wp-2fa aiowps all-in-one-wp-security-and-firewall wp-sitemap google-sitemap-generator broken-link-checker insert-headers-and-footers wpcode wp-headers-and-footers custom-css-js siteorigin-panels wpmu-dev-seo redirection safe-svg svg-support; do c=$(curl -s -m 6 -o /dev/null -w '%{http_code}' http://127.0.0.1:32943/wp-content/plugins/$p/); if [ \"$c\" != \"404\" ]; then echo \"HIT $c $p\"; fi; done; echo DONE","timeout":120},"identifier":"brute_plugin_dirs"}
```

