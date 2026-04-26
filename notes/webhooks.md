# WEBHOOKS

- A webhook is just an event that's sent to your server by an external service when something happens.
- For eg, on an online education platform w/ a payment gateway integrated... when a student makes a payment for an educational package, the payment processor sends a webhook to the education platform's servers so that they can unlock/upgrade that particular student's membership.
- Webhook handlers must be idempotent (same results no matter how many times a task is executed) because the system on the other side may retry the request multiple times.

