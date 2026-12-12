"""CostGoblin banner for the HTML report's footer.

One dark card in CostGoblin's colours: the goblin, what CostGoblin is and a link to it,
and under a rule the coffee note that used to be a card of its own. It takes the width of
the report: on a wide page the button to CostGoblin sits at the right, above the coffee one.

The goblin is embedded in the page, so a report stays one file and opening it asks
costgoblin.com for nothing.
"""

from __future__ import annotations

from html import escape


# The link says where the visit comes from, since it sends no referrer: the tag names the
# tool and the report, never the account, the bucket or the reader.
COSTGOBLIN_URL = "https://costgoblin.com/?utm_source=sp-autopilot&utm_medium=report"
COFFEE_URL = "https://buymeacoffee.com/etiennechak"

# docs/goblin-320.png of etiennechabert/cost-goblin, scaled to 264x217 and saved as WebP
# (quality 70). Shown at 132x109, half of that, so it stays sharp on a 2x screen.
_GOBLIN_WEBP_BASE64 = (
    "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"
)

# Colours of costgoblin.com. The card prints with its background (print-color-adjust), or a
# report saved as PDF would show light text on a white page, and in one piece (break-inside),
# or a page break could cut it in two. ".cg-banner p" clears the margin the footer gives its
# paragraphs, so a paragraph of the card that has a margin of its own (the title) is named
# with two classes, or that rule would clear it too. Under 600px the coffee button may wrap:
# on a 320px screen "Buy me a coffee anyway" is wider than the card.
BANNER_CSS = """
        .cg-banner {
            margin: 20px 0 0;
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
            break-inside: avoid;
        }
        .cg-banner p {
            margin: 0;
            text-wrap: pretty;
        }
        .cg-banner-main {
            display: grid;
            grid-template-columns: auto 1fr auto;
            grid-template-areas: "goblin text cta";
            align-items: end;
            column-gap: 20px;
            padding: 20px 24px 0;
        }
        .cg-banner-goblin {
            grid-area: goblin;
            display: block;
            width: 132px;
            height: auto;
        }
        .cg-banner-text {
            grid-area: text;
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
        .cg-banner .cg-banner-title {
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
            grid-area: cta;
            align-self: center;
            margin-bottom: 20px;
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
        @media (max-width: 820px) {
            .cg-banner-main {
                grid-template-columns: auto 1fr;
                grid-template-areas: "goblin text" "goblin cta";
            }
            .cg-banner-text {
                padding-bottom: 12px;
            }
            .cg-banner-cta {
                justify-self: start;
            }
        }
        @media (max-width: 600px) {
            .cg-banner-main {
                grid-template-columns: 1fr;
                grid-template-areas: "text" "cta" "goblin";
            }
            .cg-banner-coffee {
                flex-direction: column;
                align-items: flex-start;
            }
            .cg-banner-coffee-cta {
                white-space: normal;
            }
        }
"""


def render_banner(monthly_savings: float) -> str:
    """The footer's banner: CostGoblin on top, the coffee note under it."""
    # Compared as it is printed, so a fraction of a cent never reads "save $0.00"
    if round(monthly_savings, 2) > 0:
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
                    </div>
                    <a class="cg-banner-cta" href="{escape(COSTGOBLIN_URL)}" target="_blank" rel="noopener noreferrer">Get CostGoblin →</a>
                </div>
                <div class="cg-banner-coffee">
                    <p>{coffee_text}</p>
                    <a class="cg-banner-coffee-cta" href="{COFFEE_URL}" target="_blank" rel="noopener noreferrer">{coffee_cta}</a>
                </div>
            </div>
"""
