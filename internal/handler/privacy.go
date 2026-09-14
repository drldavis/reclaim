package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

const privacyPolicyHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="dark">
  <title>Privacy Policy - Reclaim</title>
  <style>
    :root {
      color-scheme: dark;
      background: #0f172a;
      color: #e2e8f0;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      line-height: 1.65;
    }
    body { margin: 0; }
    main { max-width: 760px; margin: 0 auto; padding: 56px 24px 80px; }
    h1, h2 { color: #f8fafc; line-height: 1.25; }
    h1 { margin: 0 0 8px; font-size: clamp(2rem, 7vw, 3.25rem); }
    h2 { margin: 40px 0 12px; font-size: 1.25rem; }
    p, li { color: #cbd5e1; }
    ul { padding-left: 22px; }
    .eyebrow { color: #f59e0b; font-size: 0.8rem; font-weight: 700; letter-spacing: 0.12em; text-transform: uppercase; }
    .effective { margin-top: 0; color: #94a3b8; }
    a { color: #fbbf24; }
  </style>
</head>
<body>
  <main>
    <div class="eyebrow">Reclaim</div>
    <h1>Privacy Policy</h1>
    <p class="effective">Effective September 3, 2026</p>

    <p>Reclaim is a business application operated by Dallin Davis in Utah, United States. This Privacy Policy explains how Reclaim collects, uses, stores, and shares information when authorized users access the Reclaim mobile application and related services.</p>

    <h2>Information we collect</h2>
    <ul>
      <li><strong>Account information:</strong> name, email address, company or organization, authentication identifiers, and session information.</li>
      <li><strong>Job and claim information:</strong> information entered by customer companies and their users, which may include insured names and contact details, property addresses, loss dates, insurance companies, policy and claim numbers, adjuster details, room information, work quantities, water categories, and moisture readings.</li>
      <li><strong>Photos and documents:</strong> room or job photos selected or captured by users, associated metadata, and reports or export files generated from customer records.</li>
      <li><strong>Technical and support information:</strong> IP addresses, request and error logs, device and app version details supplied in support requests, and communications sent to us.</li>
    </ul>
    <p>Reclaim requests camera and photo-library access only so users can capture or select job photos. Reclaim does not use these permissions for advertising or cross-app tracking.</p>

    <h2>How we use information</h2>
    <p>We use information to authenticate users, provide and secure the service, organize customer records, store and display job documentation, generate reports and exports, respond to support requests, diagnose reliability problems, prevent misuse, and comply with legal obligations.</p>

    <h2>Customer-provided personal information</h2>
    <p>Customer companies may enter personal information about insured people, adjusters, employees, or other individuals. Reclaim processes this information to provide the service on the customer's behalf. The customer company is responsible for determining what information its users enter and for having an appropriate basis to collect and use it. Requests concerning information entered by a customer should generally be directed to that customer first.</p>

    <h2>How we share information</h2>
    <p>We may disclose information:</p>
    <ul>
      <li>To authorized users within the applicable customer company.</li>
      <li>To service providers that support authentication, application hosting, database hosting, object storage, and related infrastructure, including Clerk, Railway, and Cloudflare R2. These providers process information for the services they supply to us.</li>
      <li>When required by law, legal process, or a valid government request, or when reasonably necessary to protect users, the service, or others.</li>
      <li>As part of a merger, acquisition, financing, reorganization, or sale of all or part of the business, subject to applicable law.</li>
    </ul>
    <p>We do not sell personal information. We do not share personal information for cross-context behavioral advertising, and the app does not use advertising or tracking SDKs.</p>

    <h2>Data retention and deletion</h2>
    <p>We retain customer and account information while it is needed to provide the service to the customer company. Authorized users may delete individual job records in the app. An authorized company representative may request deletion of the company's account data by contacting us. We may retain limited information for a reasonable period in backups, for security and fraud prevention, or when required by law. When retained for those purposes, information is not used for other purposes.</p>

    <h2>Data security</h2>
    <p>We use administrative, technical, and organizational safeguards designed to protect information, including encrypted network connections and tenant-based access controls. No storage or transmission system can be guaranteed to be completely secure.</p>

    <h2>Your choices and requests</h2>
    <p>Depending on your relationship with a customer company and applicable law, you may request access to, correction of, or deletion of personal information. Company users should contact their company administrator when possible. You may also contact us using the address below. We may need to verify your identity and authority before fulfilling a request.</p>

    <h2>Children's privacy</h2>
    <p>Reclaim is intended for business use and is not directed to children under 13. We do not knowingly collect personal information directly from children.</p>

    <h2>United States processing</h2>
    <p>Reclaim is offered to businesses in the United States. Information is processed and stored in the United States or in other locations used by our service providers, subject to their safeguards and applicable law.</p>

    <h2>Changes to this policy</h2>
    <p>We may update this policy as the service or applicable requirements change. We will post the revised policy here and update its effective date.</p>

    <h2>Contact us</h2>
    <p>Dallin Davis<br>Utah, United States<br><a href="mailto:support@reclaim.construction">support@reclaim.construction</a></p>
  </main>
</body>
</html>`

// PrivacyPolicy serves Reclaim's public privacy policy without authentication.
func PrivacyPolicy(c echo.Context) error {
	return c.HTML(http.StatusOK, privacyPolicyHTML)
}
