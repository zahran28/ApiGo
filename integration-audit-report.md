# Full-Stack Integration Audit Report — ZAZA E-Commerce

> **Generated**: Phase 5 Integration Audit
> **Backend**: Go REST API (chi router, Clean Architecture)
> **Frontend**: Next.js (TypeScript)
> **Scope**: All 80+ backend endpoints vs 50+ frontend API calls

---

## Table of Contents

1. [Backend Endpoint Inventory](#1-backend-endpoint-inventory)
2. [Frontend API Call Inventory](#2-frontend-api-call-inventory)
3. [Cross-Reference Matrix](#3-cross-reference-matrix)
4. [Critical Findings](#4-critical-findings)
5. [Contract Mismatches](#5-contract-mismatches)
6. [Coverage Gaps](#6-coverage-gaps)
7. [Security Inconsistencies](#7-security-inconsistencies)
8. [Prioritized Fix List](#8-prioritized-fix-list)
9. [Testing Checklist](#9-testing-checklist)

---

## 1. Backend Endpoint Inventory

### Auth Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 1 | POST | `/api/v1/auth/register` | Public (strict rate) | `Register` | auth_handler.go |
| 2 | POST | `/api/v1/auth/login` | Public (strict rate) | `Login` | auth_handler.go |
| 3 | POST | `/api/v1/auth/forgot-password` | Public (strict rate) | `ForgotPassword` | auth_handler.go |
| 4 | POST | `/api/v1/auth/reset-password` | Public (strict rate) | `ResetPassword` | auth_handler.go |
| 5 | POST | `/api/v1/auth/refresh` | Public | `RefreshToken` | auth_handler.go |
| 6 | POST | `/api/v1/auth/exchange-token` | Public | `ExchangeOAuthToken` | auth_handler.go |
| 7 | GET | `/api/v1/auth/google` | Public | `GoogleOAuthRedirect` | auth_handler.go |
| 8 | GET | `/api/v1/auth/google/callback` | Public | `GoogleOAuthCallback` | auth_handler.go |
| 9 | GET | `/api/v1/auth/facebook` | Public | `FacebookOAuthRedirect` | auth_handler.go |
| 10 | GET | `/api/v1/auth/facebook/callback` | Public | `FacebookOAuthCallback` | auth_handler.go |
| 11 | POST | `/api/v1/auth/facebook/complete-profile` | Public | `FacebookCompleteProfile` | auth_handler.go |
| 12 | POST | `/api/v1/auth/logout` | Auth | `Logout` | auth_handler.go |
| 13 | POST | `/api/v1/auth/link/{provider}` | Auth | `LinkProvider` | auth_handler.go |
| 14 | PATCH | `/api/v1/auth/me/deactivate` | Auth | `DeactivateSelf` | auth_handler.go |
| 15 | GET | `/api/v1/auth/mfa/setup` | Auth | `SetupMFA` | auth_handler.go |
| 16 | POST | `/api/v1/auth/mfa/verify` | Auth | `VerifyMFA` | auth_handler.go |
| 17 | GET | `/api/v1/auth/users` | Admin | `GetAllUsers` | auth_handler.go |
| 18 | POST | `/api/v1/auth/staff/register` | Admin | `RegisterStaff` | auth_handler.go |
| 19 | PUT | `/api/v1/auth/users/{id}/role` | Admin | `UpdateUserRole` | auth_handler.go |
| 20 | PATCH | `/api/v1/auth/users/{id}/status` | Admin | `UpdateUserStatus` | auth_handler.go |

### Product & Catalog Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 21 | GET | `/api/v1/catalog/products` | Public | `SearchProducts` | product_handler.go |
| 22 | GET | `/api/v1/catalog/products/{slug}` | Public | `GetProductBySlug` | product_handler.go |
| 23 | GET | `/api/v1/catalog/products/admin` | Admin | `GetAdminProducts` | product_handler.go |
| 24 | POST | `/api/v1/catalog/products` | Admin | `CreateProduct` | product_handler.go |
| 25 | PUT | `/api/v1/catalog/products/{id}` | Admin | `UpdateProduct` | product_handler.go |
| 26 | PATCH | `/api/v1/catalog/products/{id}/status` | Admin | `ToggleProductStatus` | product_handler.go |
| 27 | GET | `/api/v1/catalog/categories` | Public | `GetCategories` | product_handler.go |
| 28 | POST | `/api/v1/catalog/products/categories` | Admin | `CreateCategory` | product_handler.go |
| 29 | PUT | `/api/v1/catalog/products/categories/{id}` | Admin | `UpdateCategory` | product_handler.go |
| 30 | DELETE | `/api/v1/catalog/products/categories/{id}` | Admin | `DeleteCategory` | product_handler.go |

> **Note**: Admin products/categories are ALSO mounted under `/api/v1/admin/products` and `/api/v1/admin/categories` via `router.go` L162-198.

### Cart Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 31 | GET | `/api/v1/cart` | OptionalAuth | `GetCart` | cart_handler.go |
| 32 | POST | `/api/v1/cart` | OptionalAuth | `AddToCart` | cart_handler.go |
| 33 | PUT | `/api/v1/cart/{product_id}` | OptionalAuth | `UpdateQuantity` | cart_handler.go |
| 34 | DELETE | `/api/v1/cart/{product_id}` | OptionalAuth | `RemoveItem` | cart_handler.go |

### Order Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 35 | POST | `/api/v1/orders` | Auth | `CreateOrder` | order_handler.go |
| 36 | GET | `/api/v1/orders` | Auth | `GetOrderList` | order_handler.go |
| 37 | GET | `/api/v1/orders/{id}` | Auth | `GetOrderDetail` | order_handler.go |
| 38 | GET | `/api/v1/orders/{id}/receipt` | Auth | `GetDigitalReceipt` | order_handler.go |
| 39 | GET | `/api/v1/orders/{id}/invoice` | Auth | `DownloadInvoice` | order_handler.go |
| 40 | GET | `/api/v1/track/{order_number}` | Public | `TrackOrder` | order_handler.go |

### Admin Order Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 41 | GET | `/api/v1/admin/orders` | Staff | `GetAllOrdersAdmin` | order_handler.go |
| 42 | PATCH | `/api/v1/admin/orders/{id}/status` | Staff | `UpdateOrderStatusAdmin` | order_handler.go |
| 43 | PATCH | `/api/v1/admin/orders/bulk-status` | Staff | `BulkUpdateOrderStatusAdmin` | order_handler.go |
| 44 | POST | `/api/v1/admin/orders/{id}/allocate-biteship` | Staff | `AllocateBiteshipOrderAdmin` | order_handler.go |
| 45 | GET | `/api/v1/admin/orders/{id}/shipping-label` | Staff | `DownloadShippingLabelAdmin` | order_handler.go |
| 46 | GET | `/api/v1/admin/orders/bulk-shipping-labels` | Staff | `DownloadBulkShippingLabelsAdmin` | order_handler.go |

### Checkout Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 47 | POST | `/api/v1/checkout/address` | OptionalAuth | `SubmitAddress` | checkout_handler.go |
| 48 | GET | `/api/v1/checkout/shipping/rates` | OptionalAuth | `GetShippingRates` | checkout_handler.go |
| 49 | POST | `/api/v1/checkout/shipping` | OptionalAuth | `SelectShipping` | checkout_handler.go |
| 50 | POST | `/api/v1/checkout/payment` | OptionalAuth | `SubmitPayment` | checkout_handler.go |
| 51 | GET | `/api/v1/checkout/session` | OptionalAuth | `GetSession` | checkout_handler.go |
| 52 | DELETE | `/api/v1/checkout/session` | OptionalAuth | `DeleteSession` | checkout_handler.go |
| 53 | GET | `/api/v1/checkout/validate-stock` | OptionalAuth | `ValidateStock` | checkout_handler.go |
| 54 | GET | `/api/v1/checkout/order-status/{orderNumber}` | OptionalAuth | `GetOrderStatus` | checkout_handler.go |

### Payment Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 55 | POST | `/api/v1/payments/midtrans-webhook` | Public | `HandleMidtransWebhook` | payment_handler.go |

### Admin Payment
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 56 | POST | `/api/v1/admin/payments/{id}/refund` | Staff (via router) | `RefundOrderAdmin` | payment_handler.go |

> **⚠️ CRITICAL**: `RefundOrderAdmin` handler exists but is **NOT** wired to any route in `router.go`. The frontend calls it at `/admin/payments/${orderId}/refund`. This is a **PHANTOM ENDPOINT**.

### Address Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 57 | POST | `/api/v1/addresses` | Auth | `Create` | address_handler.go |
| 58 | GET | `/api/v1/addresses` | Auth | `GetAll` | address_handler.go |
| 59 | GET | `/api/v1/addresses/{id}` | Auth | `GetByID` | address_handler.go |
| 60 | PUT | `/api/v1/addresses/{id}` | Auth | `Update` | address_handler.go |
| 61 | DELETE | `/api/v1/addresses/{id}` | Auth | `Delete` | address_handler.go |
| 62 | PATCH | `/api/v1/addresses/{id}/primary` | Auth | `SetPrimary` | address_handler.go |

### Review Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 63 | GET | `/api/v1/products/{id}/reviews` | Public | `GetProductReviews` | review_handler.go |
| 64 | POST | `/api/v1/reviews` | ReviewToken | `CreateReview` | review_handler.go |
| 65 | POST | `/api/v1/me/reviews` | Auth | `CreateReviewAuth` | review_handler.go |
| 66 | GET | `/api/v1/me/reviews` | Auth | `GetMyReviews` | review_handler.go |
| 67 | DELETE | `/api/v1/me/reviews/{id}` | Auth | `DeleteMyReview` | review_handler.go |
| 68 | GET | `/api/v1/admin/reviews` | Staff | `GetAllReviews` | review_handler.go |
| 69 | POST | `/api/v1/admin/reviews/{id}/reply` | Staff | `ReplyReview` | review_handler.go |
| 70 | DELETE | `/api/v1/admin/reviews/{id}` | Staff | `DeleteReviewAdmin` | review_handler.go |

### Logistics Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 71 | GET | `/api/v1/logistics/areas` | OptionalAuth | `SearchAreas` | logistics_handler.go |
| 72 | POST | `/api/v1/logistics/rates` | OptionalAuth | `GetRates` | logistics_handler.go |

### Wishlist Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 73 | GET | `/api/v1/wishlist` | Auth | `GetWishlist` | wishlist_handler.go |
| 74 | POST | `/api/v1/wishlist` | Auth | `AddToWishlist` | wishlist_handler.go |
| 75 | DELETE | `/api/v1/wishlist/{product_id}` | Auth | `RemoveFromWishlist` | wishlist_handler.go |

### Notification Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 76 | GET | `/api/v1/notifications` | Auth | `GetNotifications` | notification_handler.go |
| 77 | PUT | `/api/v1/notifications/read-all` | Auth | `MarkAllAsRead` | notification_handler.go |
| 78 | GET | `/api/v1/notifications/unread-count` | Auth | `GetUnreadCount` | notification_handler.go |
| 79 | PUT | `/api/v1/notifications/{id}/read` | Auth | `MarkAsRead` | notification_handler.go |
| 80 | GET | `/api/v1/notifications/order` | Auth | `GetOrderNotifications` | notification_handler.go |
| 81 | GET | `/api/v1/notifications/order/unread-count` | Auth | `GetOrderUnreadCount` | notification_handler.go |
| 82 | PATCH | `/api/v1/notifications/order/read-all` | Auth | `MarkOrderAllAsRead` | notification_handler.go |
| 83 | PATCH | `/api/v1/notifications/order/{id}/read` | Auth | `MarkOrderAsRead` | notification_handler.go |
| 84 | GET | `/api/v1/notifications/order/stream` | Auth | `StreamNotifications` (SSE) | notification_handler.go |

### Banner Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 85 | GET | `/api/v1/banners` | Public | `GetBanners` | banner_handler.go |
| 86 | GET | `/api/v1/admin/banners` | Admin | `GetAllBanners` | banner_handler.go |
| 87 | POST | `/api/v1/admin/banners` | Admin | `CreateBanner` | banner_handler.go |
| 88 | PUT | `/api/v1/admin/banners/{id}` | Admin | `UpdateBanner` | banner_handler.go |
| 89 | PATCH | `/api/v1/admin/banners/{id}/status` | Admin | `ToggleBannerStatus` | banner_handler.go |
| 90 | DELETE | `/api/v1/admin/banners/{id}` | Admin | `DeleteBanner` | banner_handler.go |

### Player Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 91 | GET | `/api/v1/players` | Public | `GetPlayers` | player_handler.go |
| 92 | GET | `/api/v1/admin/players` | Admin | `GetAllAdmin` | player_handler.go |
| 93 | POST | `/api/v1/admin/players` | Admin | `CreatePlayer` | player_handler.go |

### Voucher Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 94 | POST | `/api/v1/vouchers/validate` | Public | `ValidateVoucher` | voucher_handler.go |
| 95 | POST | `/api/v1/vouchers/apply` | Auth | `ApplyVoucher` | voucher_handler.go |
| 96 | GET | `/api/v1/admin/vouchers` | Admin | `ListVouchers` | voucher_handler.go |
| 97 | POST | `/api/v1/admin/vouchers` | Admin | `CreateVoucher` | voucher_handler.go |
| 98 | PUT | `/api/v1/admin/vouchers/{id}` | Admin | `UpdateVoucher` | voucher_handler.go |
| 99 | DELETE | `/api/v1/admin/vouchers/{id}` | Admin | `DeactivateVoucher` | voucher_handler.go |

### Locale Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 100 | GET | `/api/v1/locale/options` | Public | `GetLocaleOptions` | locale_handler.go |
| 101 | POST | `/api/v1/locale/guest` | Public | `SetGuestPreference` | locale_handler.go |
| 102 | GET | `/api/v1/locale/preference` | Auth | `GetMyPreference` | locale_handler.go |
| 103 | PUT | `/api/v1/locale/preference` | Auth | `SetMyPreference` | locale_handler.go |
| 104 | PUT | `/api/v1/locale/fx-rates` | Admin | `UpdateFXRate` | locale_handler.go |

### Chat Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 105 | GET | `/api/v1/ws/chat` | WSToken | `ServeWS` | chat_handler.go |
| 106 | GET | `/api/v1/ws/admin/chat/{user_id}` | WSAdmin | `AdminServeWS` | chat_handler.go |
| 107 | GET | `/api/v1/chat/history` | Auth | `GetHistory` | chat_handler.go |
| 108 | GET | `/api/v1/admin/chat/rooms` | Admin | `GetAdminRooms` | chat_handler.go |
| 109 | GET | `/api/v1/admin/chat/history/{user_id}` | Admin | `GetAdminHistory` | chat_handler.go |

### Currency Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 110 | GET | `/api/v1/currency/rates` | Public | `GetRates` | currency_handler.go |

### Upload Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 111 | GET | `/api/v1/admin/uploads/signed-url` | Admin | `GetSignedURL` | upload_handler.go |

### Tax Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 112 | GET | `/api/v1/taxes` | Public | `GetActive` | admin_tax_handler.go |
| 113 | GET | `/api/v1/admin/taxes` | Staff | `GetAll` | admin_tax_handler.go |
| 114 | POST | `/api/v1/admin/taxes` | Staff | `Create` | admin_tax_handler.go |
| 115 | GET | `/api/v1/admin/taxes/{id}` | Staff | `GetByID` | admin_tax_handler.go |
| 116 | PUT | `/api/v1/admin/taxes/{id}` | Staff | `Update` | admin_tax_handler.go |
| 117 | DELETE | `/api/v1/admin/taxes/{id}` | Staff | `Delete` | admin_tax_handler.go |
| 118 | PATCH | `/api/v1/admin/taxes/{id}/toggle` | Staff | `ToggleStatus` | admin_tax_handler.go |

### Refund Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 119 | GET | `/api/v1/refunds` | Auth | `GetUserRefunds` | refund_handler.go |
| 120 | POST | `/api/v1/orders/{id}/refund` | Auth | `RequestRefund` | refund_handler.go |
| 121 | GET | `/api/v1/orders/{id}/refund` | Auth | `GetRefundStatus` | refund_handler.go |
| 122 | GET | `/api/v1/admin/refunds` | Admin | `AdminGetAllRefunds` | refund_handler.go |
| 123 | GET | `/api/v1/admin/refunds/{id}` | Admin | `AdminGetRefundByID` | refund_handler.go |
| 124 | PATCH | `/api/v1/admin/refunds/{id}/approve` | Admin | `AdminApproveRefund` | refund_handler.go |
| 125 | PATCH | `/api/v1/admin/refunds/{id}/reject` | Admin | `AdminRejectRefund` | refund_handler.go |

### Broadcast Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 126 | POST | `/api/v1/admin/broadcasts` | Staff | `CreateAndSend` | broadcast_handler.go |
| 127 | GET | `/api/v1/admin/broadcasts` | Staff | `ListBroadcasts` | broadcast_handler.go |
| 128 | GET | `/api/v1/admin/broadcasts/{id}` | Staff | `GetBroadcast` | broadcast_handler.go |
| 129 | GET | `/api/v1/admin/broadcasts/{id}/recipients` | Staff | `ListRecipients` | broadcast_handler.go |

### Broadcast Template Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 130 | POST | `/api/v1/admin/templates` | Staff | `Create` | broadcast_template_handler.go |
| 131 | GET | `/api/v1/admin/templates` | Staff | `List` | broadcast_template_handler.go |
| 132 | GET | `/api/v1/admin/templates/{id}` | Staff | `Get` | broadcast_template_handler.go |
| 133 | PUT | `/api/v1/admin/templates/{id}` | Staff | `Update` | broadcast_template_handler.go |
| 134 | DELETE | `/api/v1/admin/templates/{id}` | Staff | `Delete` | broadcast_template_handler.go |

### Webhook Module
| # | Method | Path | Auth | Handler | File |
|---|--------|------|------|---------|------|
| 135 | POST | `/webhooks/resend` | Signature | `HandleResend` | webhook_handler.go |
| 136 | POST | `/webhooks/biteship` | Signature | `HandleBiteship` | webhook_handler.go |

### Infrastructure
| # | Method | Path | Auth | Handler |
|---|--------|------|------|---------|
| 137 | GET | `/health` | Public | inline |
| 138 | GET | `/api/v1/health` | Public | inline |
| 139 | GET | `/ready` | Public | inline |
| 140 | GET | `/metrics` | Admin | promhttp |

---

## 2. Frontend API Call Inventory

| # | Frontend File | Method | URL Called | Notes |
|---|--------------|--------|------------|-------|
| F1 | `login/page.tsx` | POST | `/auth/login` | ✅ |
| F2 | `admin-login/page.tsx` | POST | `/auth/login` | ✅ Same endpoint |
| F3 | `register/page.tsx` | POST | `/auth/register` | ✅ |
| F4 | `register/page.tsx` | POST | `/auth/login` | Auto-login after register |
| F5 | `register/page.tsx` | POST | `/cart/merge` | ⚠️ **PHANTOM** |
| F6 | `AuthContext.tsx` | POST | `/cart/merge` | ⚠️ **PHANTOM** |
| F7 | `AuthContext.tsx` | POST | `/auth/logout` | ✅ |
| F8 | `oauth-callback/page.tsx` | POST | `/cart/merge` | ⚠️ **PHANTOM** |
| F9 | `customer/DashboardContent.tsx` | POST | `/auth/me/deactivate` | ⚠️ Method mismatch |
| F10 | `cart/CartActions.tsx` | DELETE | `/cart/items/${productId}` | ⚠️ Path mismatch |
| F11 | `cart/CartActions.tsx` | POST | `/cart/items` | ⚠️ Path mismatch |
| F12 | `CartContext.tsx` | GET | `/cart` | ✅ |
| F13 | `CartContext.tsx` | POST | `/cart` | ✅ |
| F14 | `CartContext.tsx` | PUT | `/cart/${productId}` | ✅ |
| F15 | `CartContext.tsx` | DELETE | `/cart/${productId}` | ✅ |
| F16 | `CartContext.tsx` | POST | `/vouchers/validate` | ✅ |
| F17 | `checkout/page.tsx` | DELETE | `/checkout/session` | ✅ |
| F18 | `checkout/page.tsx` | POST | `/checkout/shipping` | ✅ |
| F19 | `checkout/CheckoutForm.tsx` | POST | `/orders` | ✅ |
| F20 | `checkout/hooks/useCheckoutSession.ts` | GET | `/checkout/session` | ✅ |
| F21 | `checkout/hooks/useCheckoutSession.ts` | GET | `/addresses` | ✅ |
| F22 | `checkout/hooks/useShippingRates.ts` | GET | `/logistics/areas?q=` | ✅ |
| F23 | `WishlistContext.tsx` | POST | `/wishlist` | ✅ |
| F24 | `WishlistContext.tsx` | DELETE | `/wishlist/${productId}` | ✅ |
| F25 | `notifications/page.tsx` | PATCH | `/notifications/order/${id}/read` | ✅ |
| F26 | `notifications/page.tsx` | PATCH | `/notifications/order/read-all` | ✅ |
| F27 | `NotificationsDropdown.tsx` | PATCH | `/notifications/order/${id}/read` | ✅ |
| F28 | `NotificationsDropdown.tsx` | PATCH | `/notifications/order/read-all` | ✅ |
| F29 | `RegionCurrencyModal.tsx` | PUT | `/users/preferences` | ⚠️ **PHANTOM** |
| F30 | `RegionCurrencyModal.tsx` | POST | `/guest/preferences` | ⚠️ **PHANTOM** |
| F31 | `ReviewSection.tsx` | POST | `/me/reviews` | ✅ |
| F32 | `ReviewSection.tsx` | DELETE | `/me/reviews/${reviewId}` | ✅ |
| F33 | `review/page.tsx` | POST | `/reviews?token=` | ✅ |
| F34 | `Customer/RefundModal.tsx` | POST | `/orders/${orderID}/refund` | ✅ |
| F35 | `lib/api.ts` | GET | `/track/${code}?email=` | ✅ |
| F36 | `lib/api.ts` | GET | `/orders?limit=&page=` | ✅ |
| F37 | `lib/api.ts` | GET | `/addresses` | ✅ |
| F38 | `lib/api.ts` | POST | `/addresses` | ✅ |
| F39 | `lib/api.ts` | PUT | `/addresses/${id}` | ✅ |
| F40 | `lib/api.ts` | DELETE | `/addresses/${id}` | ✅ |
| F41 | `lib/api.ts` | PATCH | `/addresses/${id}/primary` | ✅ |
| F42 | `lib/gcs-upload.ts` | GET | `/admin/uploads/signed-url` | ✅ |
| F43 | `admin/settings/page.tsx` | PATCH | `/admin/banners/${id}/status` | ✅ |
| F44 | `admin/settings/page.tsx` | DELETE | `/admin/banners/${id}` | ✅ |
| F45 | `admin/settings/page.tsx` | POST/PUT | `/admin/banners` or `/admin/banners/${id}` | ✅ |
| F46 | `admin/settings/page.tsx` | DELETE | `/admin/vouchers/${id}` | ✅ |
| F47 | `admin/taxes/page.tsx` | POST | `/admin/taxes` | ✅ |
| F48 | `admin/taxes/page.tsx` | PATCH | `/admin/taxes/${id}/toggle` | ✅ |
| F49 | `admin/taxes/page.tsx` | DELETE | `/admin/taxes/${id}` | ✅ |
| F50 | `admin/users/page.tsx` | GET | `/admin/users` | ⚠️ Path mismatch |
| F51 | `admin/users/page.tsx` | POST | `/auth/staff/register` | ✅ |
| F52 | `admin/users/page.tsx` | PUT | `/admin/users/${userId}/role` | ⚠️ Method mismatch |
| F53 | `admin/users/page.tsx` | PATCH | `/auth/users/${userId}/status` | ✅ |
| F54 | `staff/orders/page.tsx` | POST | `/admin/orders/${id}/allocate-biteship` | ✅ |
| F55 | `staff/orders/page.tsx` | PATCH | `/admin/orders/${id}/status` | ✅ |
| F56 | `staff/orders/page.tsx` | PATCH | `/admin/orders/bulk-status` | ✅ |
| F57 | `staff/reviews/page.tsx` | POST | `/admin/reviews/${id}/reply` | ✅ |
| F58 | `staff/shipping/page.tsx` | PATCH | `/admin/orders/${id}/status` | ✅ |
| F59 | `staff/shipping/page.tsx` | PATCH | `/admin/orders/bulk-status` | ✅ |
| F60 | `staff/StaffOrderActions.tsx` | PATCH | `/admin/orders/${id}/status` | ✅ |
| F61 | `staff/StaffOrderActions.tsx` | POST | `/admin/payments/${orderId}/refund` | ⚠️ **PHANTOM** |
| F62 | `staff/inventory/page.tsx` | PUT | `/admin/products/${id}` | ✅ |

---

## 3. Cross-Reference Matrix

### ✅ Fully Matched (No Issues)
Auth login, register, logout, refresh, forgot-password, reset-password, MFA, OAuth, staff register, user status toggle, products CRUD, cart CRUD (via CartContext), orders, checkout flow, addresses, wishlist, notifications, reviews (public + auth + admin), banners, vouchers, taxes, logistics, uploads, track, refunds (customer).

---

## 4. Critical Findings

### 🔴 CRIT-01: Phantom Endpoint — `POST /cart/merge`

> [!CAUTION]
> **The frontend calls `POST /cart/merge` in 3 locations, but this endpoint was explicitly REMOVED from the backend** (see `cart_handler.go` L35-37 comment: "MED-08: MergeCart endpoint removed").

**Impact**: Every login and OAuth callback silently fail the merge call. Guest cart items are **lost** on login.

| File | Line |
|------|------|
| `AuthContext.tsx` | L116 |
| `register/page.tsx` | L65 |
| `oauth-callback/page.tsx` | L86 |

**Fix**: Either re-implement the merge endpoint on the backend, or remove the frontend calls and implement automatic server-side merge during login.

---

### 🔴 CRIT-02: Phantom Endpoint — `POST /admin/payments/{id}/refund`

> [!CAUTION]
> The `RefundOrderAdmin` handler exists in `payment_handler.go` (L64-90) but **is NOT wired to any route** in `router.go`. The frontend calls it from `StaffOrderActions.tsx` L48.

**Impact**: Staff "Refund Dana" button always returns **404 Not Found**.

**Fix**: Add the route in `router.go` inside the admin orders group:
```go
r.Post("/{id}/refund", paymentHdl.RefundOrderAdmin)
```
Or mount under a new `/admin/payments` sub-route.

---

### 🔴 CRIT-03: Phantom Endpoints — `/users/preferences` and `/guest/preferences`

> [!CAUTION]
> `RegionCurrencyModal.tsx` calls `PUT /users/preferences` (L31) and `POST /guest/preferences` (L38). **Neither endpoint exists on the backend.**

**Impact**: Region/currency preference syncing to server silently fails (error is caught and suppressed). User preferences are only saved in `localStorage`, not backed by server state.

**Backend has**: `PUT /locale/preference` and `POST /locale/guest` — different paths.

**Fix**: Update frontend to use:
- `PUT /locale/preference` (authenticated)
- `POST /locale/guest` (public)

---

### 🟠 HIGH-01: Path Mismatch — `CartActions.tsx` uses wrong cart paths

`cart/CartActions.tsx` calls:
- `DELETE /cart/items/${productId}` (L15) — Backend expects: `DELETE /cart/${product_id}`
- `POST /cart/items` (L20) — Backend expects: `POST /cart`

**Impact**: Cart updates from the standalone `CartActions.tsx` component always return **404**. The `CartContext.tsx` uses the correct paths.

**Fix**: Update `CartActions.tsx` to use `/cart/${productId}` and `POST /cart`.

---

### 🟠 HIGH-02: Method Mismatch — `DeactivateSelf`

Frontend (`customer/DashboardContent.tsx` L65):
```typescript
await apiFetch('/auth/me/deactivate', { method: 'POST', ... })
```

Backend (`auth_handler.go` L106):
```
r.Patch("/me/deactivate", h.DeactivateSelf)
```

**Impact**: Self-deactivation always returns **405 Method Not Allowed**.

**Fix**: Change frontend to use `method: 'PATCH'`.

---

### 🟠 HIGH-03: Method Mismatch — Admin User Role Update

Frontend (`admin/users/page.tsx` L69):
```typescript
await apiFetch(`/admin/users/${userId}/role`, { method: 'PUT', ... })
```

Backend has **two** role update routes:
1. `router.go` L185: `r.Patch("/{id}/role", authHdl.UpdateUserRole)` — mounted at `/admin/users/{id}/role` with **PATCH**
2. `auth_handler.go` L119: `r.Put("/users/{id}/role", h.UpdateUserRole)` — mounted at `/auth/users/{id}/role` with **PUT**

The frontend calls the admin path `/admin/users/{id}/role` with **PUT**, but the admin route registers **PATCH**.

**Impact**: Admin role changes return **405 Method Not Allowed** on the `/admin/` path. However, the frontend call might accidentally succeed if the auth-mounted `/auth/users/{id}/role` (PUT) is reachable with the admin token.

**Fix**: Align. Either change the admin route to `PUT` or change the frontend to `PATCH`.

---

### 🟠 HIGH-04: Admin Users List — Path Ambiguity

Frontend (`admin/users/page.tsx` L34):
```typescript
const json = await apiFetch<any>('/admin/users', { token })
```

Backend has:
1. `router.go` L182-186: `GET /api/v1/admin/users` → `authHdl.GetAllUsers` (admin middleware)
2. `auth_handler.go` L117: `GET /api/v1/auth/users` → `authHdl.GetAllUsers` (admin middleware)

Both routes call the same handler—**this is fine**, but the frontend uses `/admin/users` path which goes through `staffMiddleware` (admin OR staff), NOT `adminMiddleware` (admin only).

> [!IMPORTANT]
> Staff members can access the user list via `/admin/users` since the outer `/admin` group only requires `staffMiddleware`. The `/auth/users` route requires `adminMiddleware`. This is a potential **privilege escalation** for staff-role users.

---

## 5. Contract Mismatches

### Response Shape Mismatches

| Issue | Frontend Expectation | Backend Reality |
|-------|---------------------|-----------------|
| `CartContext.fetchCart` | `json.data.items` | Backend returns `{message, data: {items, total_price}}` — ✅ OK |
| `admin/users GetAllUsers` | `json.data` array | Backend returns `{data: [...], meta: {...}}` via `OKList` — ✅ OK |
| `OrderSchema` | `data[]` with `grand_total` | Backend returns `grand_total` field — ✅ OK |

### Field Name Mismatches

| Frontend Field | Backend Field | Location |
|---------------|--------------|----------|
| `cart/items` path | `cart/{product_id}` path | CartActions.tsx vs cart_handler.go |
| `product_id` (string) in cart POST | `product_id` (uuid.UUID) | cart_handler.go expects string — ✅ OK |

---

## 6. Coverage Gaps

### Backend Endpoints With NO Frontend Coverage

| # | Endpoint | Priority |
|---|----------|----------|
| 1 | `POST /auth/forgot-password` | 🟡 Medium — No password recovery page exists |
| 2 | `POST /auth/reset-password` | 🟡 Medium — No reset password page exists |
| 3 | `POST /auth/link/{provider}` | 🟢 Low — Account linking not implemented in UI |
| 4 | `GET /auth/mfa/setup` | 🟢 Low — MFA setup not implemented in UI |
| 5 | `POST /auth/mfa/verify` | 🟢 Low — MFA verification not implemented in UI |
| 6 | `GET /orders/{id}/receipt` | 🟡 Medium — Digital receipt not accessible from order detail |
| 7 | `GET /orders/{id}/invoice` | 🟡 Medium — Invoice download not accessible from UI |
| 8 | `POST /vouchers/apply` | 🟢 Low — Only `validate` is used; `apply` may be server-internal |
| 9 | `GET /locale/options` | 🟢 Low — Locale options are hardcoded in RegionCurrencyModal |
| 10 | `GET /locale/preference` | 🟢 Low — Preference loaded from localStorage, not server |
| 11 | `PUT /locale/fx-rates` | 🟢 Low — Admin FX rate management not in UI |
| 12 | `GET /admin/orders/{id}/shipping-label` | 🟡 Medium — Shipping label download not in staff UI |
| 13 | `GET /admin/orders/bulk-shipping-labels` | 🟡 Medium — Bulk label download not in staff UI |
| 14 | `GET /admin/refunds` | 🟡 Medium — Admin refund dashboard not in UI |
| 15 | `GET /admin/refunds/{id}` | 🟡 Medium — Refund detail view not in UI |
| 16 | `PATCH /admin/refunds/{id}/approve` | 🟠 High — Refund approval not in UI |
| 17 | `PATCH /admin/refunds/{id}/reject` | 🟠 High — Refund rejection not in UI |
| 18 | `GET /currency/rates` | 🟢 Low — Exchange rates API unused |
| 19 | `GET /admin/chat/rooms` | 🟢 Low — Admin chat rooms listing unused |
| 20 | `GET /admin/chat/history/{user_id}` | 🟢 Low — Admin chat history unused |
| 21 | `DELETE /catalog/products/categories/{id}` | 🟢 Low — Category deletion not in admin UI |
| 22 | `GET /admin/broadcasts/{id}/recipients` | 🟢 Low — Recipient list not in broadcast UI |

### Frontend Pages With NO Backend Coverage

| # | Frontend Feature | Issue |
|---|-----------------|-------|
| 1 | Password Recovery UI | No `/forgot-password` or `/reset-password` page exists |
| 2 | Admin Refund Management | No refund admin page (lists, approve/reject) |
| 3 | Shipping Label Download | No UI buttons for shipping-label PDF downloads |
| 4 | Invoice Download | No UI button for customer invoice PDF |

---

## 7. Security Inconsistencies

| ID | Issue | Severity | Details |
|----|-------|----------|---------|
| SEC-01 | Staff can access admin user management | 🟠 HIGH | `/admin/users` route uses `staffMiddleware` but `/auth/users` uses `adminMiddleware`. Staff should NOT manage users. |
| SEC-02 | `/admin/users/{id}/role` accessible via `staffMiddleware` | 🟠 HIGH | Same issue as SEC-01. Role changes should require `adminMiddleware`. |
| SEC-03 | `cart/merge` removed but frontend sends POST | 🟢 LOW | Call fails silently — no security risk, just data loss |
| SEC-04 | Admin refund route unwired | 🟡 MED | `RefundOrderAdmin` handler exists with no auth middleware applied — but harmless since route isn't mounted |
| SEC-05 | Duplicate product/category admin routes | 🟡 MED | Both `/catalog/products/` and `/admin/products/` mount the same handlers. The `/catalog/products/` admin group uses `adminMiddleware` but `/admin/products/` uses `staffMiddleware`. Inconsistent authorization. |

---

## 8. Prioritized Fix List

### 🔴 P0 — Critical (Production Blockers)

| # | Issue | Action | Files |
|---|-------|--------|-------|
| P0-1 | Cart merge phantom endpoint | Re-implement `POST /cart/merge` in backend OR remove all 3 frontend calls | `cart_handler.go`, `AuthContext.tsx`, `register/page.tsx`, `oauth-callback/page.tsx` |
| P0-2 | Admin refund route not wired | Add `r.Post("/{id}/refund", paymentHdl.RefundOrderAdmin)` to admin orders route | `router.go` |
| P0-3 | DeactivateSelf method mismatch | Change frontend `POST` → `PATCH` | `customer/DashboardContent.tsx` |

### 🟠 P1 — High (Broken Features)

| # | Issue | Action | Files |
|---|-------|--------|-------|
| P1-1 | CartActions.tsx wrong paths | Fix `/cart/items/` → `/cart/` | `cart/CartActions.tsx` |
| P1-2 | Region preferences phantom endpoints | Fix `/users/preferences` → `/locale/preference`, `/guest/preferences` → `/locale/guest` | `RegionCurrencyModal.tsx` |
| P1-3 | Admin role update method mismatch | Change `router.go` admin role route to `PUT` to match frontend | `router.go` L185 |
| P1-4 | Staff access to user management | Move `/admin/users` route inside an `adminMiddleware` group | `router.go` L182-186 |

### 🟡 P2 — Medium (Missing Features)

| # | Issue | Action |
|---|-------|--------|
| P2-1 | No password recovery UI | Build `/forgot-password` and `/reset-password` Next.js pages |
| P2-2 | No refund admin UI | Build `/admin/refunds` page with list + approve/reject actions |
| P2-3 | No shipping label UI | Add PDF download buttons to staff orders page |
| P2-4 | No invoice download UI | Add invoice download to customer order detail |

### 🟢 P3 — Low (Polish)

| # | Issue | Action |
|---|-------|--------|
| P3-1 | Duplicate admin product routes | Remove duplicate routes from `/catalog/products/` admin group |
| P3-2 | No MFA UI | Build MFA setup/verify page |
| P3-3 | No account linking UI | Build OAuth account linking in profile settings |

---

## 9. Testing Checklist

### Integration Tests — P0 Fixes

- [ ] **Cart Merge**: Login with guest cart items → verify items are preserved after login
- [ ] **Admin Refund**: Staff clicks "Refund Dana" → verify Midtrans refund is initiated
- [ ] **Self Deactivation**: Customer clicks deactivate → verify account is deactivated (PATCH)

### Integration Tests — P1 Fixes

- [ ] **CartActions**: Increment/decrement quantity from standalone cart page → verify correct API path
- [ ] **Region Preferences**: Save currency preference as logged-in user → verify persistence on `/locale/preference`
- [ ] **Region Preferences**: Save currency preference as guest → verify `/locale/guest` call
- [ ] **Admin Role Change**: Admin changes user's role → verify role is updated (correct HTTP method)
- [ ] **Staff Access**: Staff user navigates to `/admin/users` → verify they get 403 (post-fix)

### E2E Smoke Test — All Modules

| Module | Test | Expected |
|--------|------|----------|
| Auth | Register → Login → Logout | 201 → 200 → 200 |
| Products | Browse catalog → View detail | 200 with products |
| Cart | Add → Update quantity → Remove → Get | 200 at each step |
| Checkout | Submit address → Get rates → Select shipping → Submit payment | 201 → 200 → 200 → 201 |
| Orders | Get order list → Get order detail | 200 with data |
| Track | Track by order number + email | 200 with tracking info |
| Wishlist | Add → Get → Remove | 201 → 200 → 204 |
| Notifications | Get order notifs → Mark read → Mark all read | 200 at each step |
| Reviews | Create (auth) → Get product reviews → Delete | 201 → 200 → 200 |
| Refunds | Customer request refund → Get status | 200 at each step |
| Banners | Admin CRUD | 201 → 200 → 200 → 200 |
| Vouchers | Validate → Admin CRUD | 200 → 201 → 200 → 204 |
| Taxes | Admin CRUD + toggle | 201 → 200 → 200 → 200 |
| Addresses | CRUD + set primary | 201 → 200 → 200 → 200 → 200 |

### Security Tests

- [ ] Staff user cannot access `GET /auth/users` (admin-only)
- [ ] Staff user cannot access `PATCH /auth/users/{id}/status` (admin-only)
- [ ] Unauthenticated user cannot access any `/admin/` route
- [ ] Rate limiting fires on 6th rapid `/auth/login` attempt
- [ ] Webhook endpoints verify signatures before processing

Viewed user.go:1-25
Viewed user.go:20-45
Searched for "CREATE TABLE users"
Viewed 20260227000002_create_users_table.up.sql:1-49
Searched for "DeletedAt"
Ran command: `Get-Content migrations/*.up.sql | Select-String "deleted_at"`
Searched for "DeletedAt"
Searched for "Unscoped"
Edited user.go

Ternyata **Biang Kerok** dari semua keanehan ini akhirnya terbongkar dari log terbaru Anda:

```text
ERROR GetOrderStatus DB Error error="pq: column users.deleted_at does not exist at column 51 (42703)"
```

### 🔍 Analisis Root Cause
1. **Schema Mismatch**: Entitas GORM `User` Anda selama ini memiliki atribut `DeletedAt`, tetapi tabel `users` di Postgres Anda **tidak memiliki kolom `deleted_at`** (ingat bahwa Anda hanya menggunakan `is_active` untuk logic user).
2. **GORM Trick**: Setiap kali kita melakukan pemanggilan query order yang menggunakan relasi tabel user (`Preload("User")`), GORM secara diam-diam menempelkan kondisi `AND users.deleted_at IS NULL`.
3. Akibatnya, query SQL meledak dengan error. GORM menganggap ini sebagai kegagalan memuat data utama yang akhirnya membuat fungsi `FindByOrderNumber` dan `FindByID` me-return `Nil` ("Order Not Found").
4. Ini menjelaskan secara mutlak mengapa **Webhook berhasil** (karena ia tidak me-load Relasi User), sementara **GetOrderStatus & Auto-Biteship gagal total** (karena kedua fungsi ini wajib me-load Relasi User).

### ✅ Solusi yang Telah Saya Lakukan
Saya telah **menghapus baris `DeletedAt gorm.DeletedAt`** dari `entity/user.go`.
Perbaikan ini secara bedah mengatasi masalah di akarnya tanpa perlu melakukan *Database Migration* yang berpotensi merusak data lama Anda.

### 🚀 Apa yang Harus Anda Lakukan Sekarang:
1. Restart server backend Anda sekali lagi (`ctrl+c` lalu `go run cmd/api/main.go`).
2. **Lakukan Checkout Ulang** (Credit Card / QRIS).
3. Anda seharusnya tidak akan lagi melihat 404, dan layar frontend Anda akan langsung transisi otomatis ke Halaman Receipt!

Silakan kabari saya hasil checkout terbarunya! Kita sudah benar-benar berada di garis finish untuk fitur ini.
Viewed order_postgres.go:15-45
Viewed payment_usecase.go:1-404
Viewed order_usecase.go:190-250
Searched for "AllocateBiteshipOrder"
Searched for "AllocateBiteshipOrder"
Viewed order_usecase.go:460-480
Ran command: `cat << 'EOF' > patch.go
package main
import "fmt"
func main() {}
EOF`
Edited checkout_usecase.go
Searched for "removeItem.*guest-session"
Viewed checkoutHelpers.ts:20-39
Searched for "GetSessionID"
Searched for "func GetSessionID"
Viewed checkout_handler.go:15-30
Viewed order_postgres.go:140-160
Searched for "func.*UpdateStatus"
Viewed order_postgres.go:45-85
Viewed checkout_usecase.go:400-450
Viewed checkout_usecase.go:350-400
Ran command: `cat << 'EOF' > patch.go
package main
import "fmt"
func main() {}
EOF`
Viewed checkout_usecase.go:450-500
Viewed order_postgres.go:110-130
Viewed order.go:1-60
Searched for "extractToken"
Searched for "removeItem"
Viewed usePaymentSubmit.ts:100-115
Viewed page.tsx:195-210
Viewed .env:1-25
Ran command: `psql "postgres://postgres:322371zahran@localhost:2801/hayu?sslmode=disable" -c "SELECT id, order_number, user_id, status FROM orders ORDER BY id DESC LIMIT 5;"`
Ran command: `Set-Content -Path check.go -Value '
package main

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Order struct {
	ID          int64
	OrderNumber string
	UserID      int64
	Status      string
	CartSessionID string
}

func main() {
	dsn := "postgres://postgres:322371zahran@localhost:2801/hayu?sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	var orders []Order
	db.Order("id desc").Limit(5).Find(&orders)
	for _, o := range orders {
		fmt.Printf("ID: %d | Num: %s | User: %d | Status: %s | Session: %s\n", o.ID, o.OrderNumber, o.UserID, o.Status, o.CartSessionID)
	}
}
'
go run check.go`
Viewed config.md:1-43
Ran command: `$env:Path += ";C:\laragon\bin\go\go1.24.1\bin"
go run check.go`

Ternyata log yang Anda kirimkan terjadi pada pukul **23:12**. Sedangkan saya menyuntikkan (patch) kode logging super detil untuk menelusuri bug *ownership check* pada pukul **23:22**. 

Artinya, backend Anda saat ini masih menjalankan versi kode sebelumnya yang melempar 404 tanpa penjelasan rinci, dan kita belum mendapatkan *insight* mengapa `AllocateBiteshipOrder` juga gagal menemukan pesanan tersebut di Database.

### 🛠️ Apa yang Terjadi Sebenarnya?
Berdasarkan log yang Anda kirim:
1. `SubmitPayment` **berhasil sepenuhnya** dan mengembalikan 201. Order sudah ada di Database (PostgreSQL).
2. `Midtrans Webhook` **berhasil menemukan** pesanan Anda (`ZAZA-20260411-99DC5`) dan mengubah statusnya menjadi `capture/ORDER`.
3. Tapi anehnya, baik **`GetOrderStatus` (polling UI)** dan **`AllocateBiteshipOrder` (auto-shipment)** sama-sama melempar error **"Order Not Found"** padahal Webhook bisa menemukannya.

### 🚀 Tolong Lakukan Ini (Langkah Diagnostik Terakhir)
Karena saya sudah menanamkan sistem *tracking log* yang sangat akurat di file `checkout_usecase.go` untuk menangkap sumber kepalsuan "Not Found" ini, mohon lakukan langkah ini:

1. **Matikan penuh (Ctrl+C) server Go Anda**.
2. Nyalakan ulang: `make run` atau `go run cmd/api/main.go`
3. Lakukan **1x Checkout Kartu Kredit** lagi.
4. Perhatikan terminal Go saat layar *loading* di frontend.
5. Kirimkan log (terutama jika ada tulisan `[WARN] GetOrderStatus ...` atau `GetOrderStatus UserID Mismatch`).

Log baru tersebut akan secara absolut membongkar apakah masalahnya di *Database Isolation* atau di *Session Cleared Prefix*. Silakan dicoba!