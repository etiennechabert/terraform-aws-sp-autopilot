"""CostGoblin banner for the HTML report's footer.

One dark card in CostGoblin's colours: the goblin, what CostGoblin is and a link to it,
and under a rule the coffee note that used to be a card of its own.

The goblin is embedded in the page, so a report stays one file and opening it asks
costgoblin.com for nothing.
"""

from __future__ import annotations


COSTGOBLIN_URL = "https://costgoblin.com"
COFFEE_URL = "https://buymeacoffee.com/etiennechak"

# docs/goblin-320.png of etiennechabert/cost-goblin, scaled to 176x145 and saved as WebP
# (quality 75). Shown at half that size, so it stays sharp on a high-density screen.
_GOBLIN_WEBP_BASE64 = (
    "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"
)

# Colours of costgoblin.com. The card prints with its background (print-color-adjust), or a
# report saved as PDF would show light text on a white page.
BANNER_CSS = """
        .cg-banner {
            max-width: 720px;
            margin: 20px auto 0;
            border: 1px solid #1a1f1a;
            border-radius: 12px;
            overflow: hidden;
            text-align: left;
            font-size: 14px;
            line-height: 1.5;
            color: #8fa08f;
            background: radial-gradient(ellipse at top left, rgba(16, 185, 129, 0.15), transparent 60%), #0d0f0d;
            -webkit-print-color-adjust: exact;
            print-color-adjust: exact;
        }
        .cg-banner p {
            margin: 0;
        }
        .cg-banner-main {
            display: flex;
            align-items: flex-end;
            gap: 20px;
            padding: 20px 24px 0;
        }
        .cg-banner-goblin {
            display: block;
            flex-shrink: 0;
            width: 132px;
            height: auto;
        }
        .cg-banner-text {
            flex: 1;
            min-width: 0;
            padding-bottom: 20px;
        }
        .cg-banner-eyebrow {
            font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
            font-size: 11px;
            letter-spacing: 0.08em;
            text-transform: uppercase;
            color: #10b981;
        }
        .cg-banner-title {
            margin: 2px 0 6px;
            font-size: 20px;
            font-weight: 700;
            line-height: 1.25;
            color: #e2e8e2;
        }
        .cg-banner-title span {
            color: #10b981;
        }
        .cg-banner-cta,
        .cg-banner-coffee-cta {
            display: inline-block;
            padding: 6px 16px;
            border-radius: 6px;
            font-weight: 700;
            text-decoration: none;
            white-space: nowrap;
            transition: transform 0.2s;
        }
        .cg-banner-cta:hover,
        .cg-banner-coffee-cta:hover {
            transform: scale(1.05);
        }
        .cg-banner-cta {
            margin-top: 12px;
            background-color: #10b981;
            color: #050505;
        }
        .cg-banner-coffee {
            display: flex;
            align-items: center;
            justify-content: space-between;
            gap: 16px;
            padding: 12px 24px;
            border-top: 1px solid #1a1f1a;
            background-color: #0a0a0a;
            font-size: 13px;
        }
        .cg-banner-coffee strong {
            color: #10b981;
        }
        .cg-banner-coffee-cta {
            flex-shrink: 0;
            background-color: #ffdd00;
            color: #000;
        }
        @media (max-width: 600px) {
            .cg-banner-main {
                flex-direction: column-reverse;
                align-items: flex-start;
                gap: 0;
            }
            .cg-banner-coffee {
                flex-direction: column;
                align-items: flex-start;
            }
        }
"""


def render_banner(monthly_savings: float) -> str:
    """The footer's banner: CostGoblin on top, the coffee note under it."""
    if monthly_savings > 0:
        coffee_text = (
            "Savings Plans Autopilot helped you save "
            f"<strong>${monthly_savings:,.2f}</strong> this month. "
            "The human behind both tools is fueled by overpriced Berlin coffees — "
            "maybe you can help?"
        )
        coffee_cta = "☕ Buy me a coffee"
    else:
        coffee_text = (
            "No savings yet — but once Savings Plans Autopilot kicks in, "
            "it'll earn its Berlin flat white."
        )
        coffee_cta = "☕ Buy me a coffee anyway"

    return f"""
            <div class="cg-banner">
                <div class="cg-banner-main">
                    <img class="cg-banner-goblin" width="132" height="109" alt="The CostGoblin goblin, sitting on a pile of gold coins"
                         src="data:image/webp;base64,{_GOBLIN_WEBP_BASE64}">
                    <div class="cg-banner-text">
                        <p class="cg-banner-eyebrow">From the author of SP Autopilot</p>
                        <p class="cg-banner-title">Know every dollar in your cloud, <span>for free</span>.</p>
                        <p>
                            CostGoblin is a free, open-source desktop app for AWS and Google Cloud cost analytics.
                            Your billing data never leaves your machine.
                        </p>
                        <a class="cg-banner-cta" href="{COSTGOBLIN_URL}" target="_blank" rel="noopener noreferrer">Get CostGoblin →</a>
                    </div>
                </div>
                <div class="cg-banner-coffee">
                    <p>{coffee_text}</p>
                    <a class="cg-banner-coffee-cta" href="{COFFEE_URL}" target="_blank" rel="noopener noreferrer">{coffee_cta}</a>
                </div>
            </div>
"""
