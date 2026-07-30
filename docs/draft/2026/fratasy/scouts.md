# Fratasy 2026 — Scout Supplement

Printable companion to [`board.csv`](../../../data/draft/2026/fratasy/). The CSV carries quantitative team grades (`team_ol`, `team_defense`, `team_env` as signed centered -2..+2). This doc carries the **prose that doesn't fit CSV cells** — team verdicts and per-player scout tags with narrative context.

Source: ChatGPT division scouts at `data/chatgpt/2026/raw/scout-report-{division}.md`, extracted to `data/chatgpt/2026/normalized/scout-{division}.json` and aggregated into `team-context.json`.

## Legend

**Grade encoding** (matches board.csv columns):

| Grade | Ordinal | Meaning for team's own offense |
|---|---:|---|
| Elite | +2 | Strong advantage |
| Above Average | +1 | Modest advantage |
| Average | 0 | Neutral / replacement-level |
| Below Average | -1 | Mild drag |
| Weak | -2 | Significant drag |

**Player tag vocabulary** (per-player context, auto-populated into the board CSV `scout_tag` column via `scripts/scout`):

- **Breakout** — Ascending profile: new role, new QB, new scheme, positive camp reports
- **Solid** — Dependable baseline expectation, no red flags
- **Concern** — Injury, coaching change, depth-chart threat, or usage risk
- **Avoid** — Bust profile: inflated ADP, historical decline, situation collapse

---

## Team-context grid

Sum column shows `team_ol + team_defense + team_env` (range -6..+6): the "net context" scalar. Higher = better fantasy environment.

### AFC East

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| BUF | +2 | +1 | +2 | **+5** |
| NE  | +1 | +1 | +1 | **+3** |
| NYJ |  0 |  0 | -1 | **-1** |
| MIA | -2 | -1 | -2 | **-5** |

### AFC North

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| BAL |  0 | +1 | +1 | **+2** |
| CIN |  0 | -1 | +2 | **+1** |
| PIT |  0 | +1 |  0 | **+1** |
| CLE | -1 | +1 | -1 | **-1** |

### AFC South

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| IND | +1 | -1 | +1 | **+1** |
| JAX |  0 | +1 |  0 | **+1** |
| HOU | -2 | +2 |  0 | **0** |
| TEN | -2 | -2 | -2 | **-6** |

### AFC West

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| DEN | +2 | +2 | +1 | **+5** |
| LAC | +1 | +1 | +1 | **+3** |
| KC  |  0 | +1 |  0 | **+1** |
| LV  |  0 | -1 | -1 | **-2** |

### NFC East

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| PHI | +2 | +1 | +1 | **+4** |
| DAL |  0 | -1 | +2 | **+1** |
| WAS | -1 | -1 |  0 | **-2** |
| NYG | -1 | -1 | -1 | **-3** |

### NFC North

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| DET | +1 |  0 | +2 | **+3** |
| CHI | +1 | -1 | +1 | **+1** |
| GB  |  0 | +1 |  0 | **+1** |
| MIN |  0 |  0 |  0 | **0** |

### NFC South

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| ATL | +1 | -1 | +1 | **+1** |
| TB  | +1 |  0 |  0 | **+1** |
| CAR |  0 |  0 |  0 | **0** |
| NO  | -1 |  0 |  0 | **-1** |

### NFC West

| Team | OL | Def | Env | Sum |
|---|---:|---:|---:|---:|
| LAR | +1 | +1 | +2 | **+4** |
| SEA | +1 | +2 | +1 | **+4** |
| SF  | +1 |  0 | +1 | **+2** |
| ARI | -2 | -1 | -1 | **-4** |

### Top / bottom environments

- **Best (Sum ≥ +4)**: BUF (+5), DEN (+5), PHI (+4), LAR (+4), SEA (+4). Overweight targets from these teams; every skill player benefits from the environment.
- **Worst (Sum ≤ -4)**: TEN (-6), MIA (-5), ARI (-4). Discount everyone here; the alpha may still be viable, but supporting-cast picks are traps.

---

## Team-by-team player callouts

Organized by division, then team. Each team row includes the scout verdict; players listed in order of fantasy relevance.

### AFC East

**Buffalo Bills** *(Sum +5)* — *Division's safest environment. Target Cook or Moore; remain price-sensitive with Allen.*
- **Josh Allen** (QB) — *Solid.* Elite QB1; cost is the only concern in one-QB.
- **James Cook III** (RB) — *Concern.* First-round RB, but 2025 represents a difficult rushing baseline to repeat.
- **DJ Moore** (WR) — *Solid.* Best relative value; projected lead receiver with Allen.
- **Khalil Shakir** (WR) — *Solid.* Useful, but Moore limits target ceilings.
- **Dalton Kincaid** (TE) — *Concern.* Moore limits TE ceiling.

**New England Patriots** *(Sum +3)* — *Excellent offense, but draft prices may assume another 14-win season. Brown is the most secure asset; Henderson's value depends on camp usage.*
- **Drake Maye** (QB) — *Solid.* Top-tier QB upside from passing efficiency plus rushing; some team-level regression is likely.
- **A.J. Brown** (WR) — *Solid.* Clear alpha receiver and probable WR1.
- **TreVeyon Henderson** (RB) — *Concern.* High ceiling, but Rhamondre Stevenson creates workload uncertainty.
- **Hunter Henry** (TE) — *Solid.* Viable late-round TE rather than a priority.

**New York Jets** *(Sum -1)* — *Buy individual volume, not the team environment. Wilson is viable at WR2 pricing; Hall requires a discount relative to elite backs.*
- **Garrett Wilson** (WR) — *Solid.* Primary target; strongest player to pursue because volume should remain concentrated.
- **Breece Hall** (RB) — *Concern.* PPR-friendly talent, but touchdown and offensive-efficiency risk remain.
- **Geno Smith** (QB) — *Concern.* Streaming QB; limited rushing ceiling.

**Miami Dolphins** *(Sum -5)* — *Achane is the only secure premium asset. The remainder of the offense should be treated as speculative.*
- **De'Von Achane** (RB) — *Concern.* Elite receiving profile and likely offensive centerpiece; line and touchdown environment increase downside.
- **Malik Willis** (QB) — *Concern.* Late rushing-upside QB, but passing and job-security risks are substantial.
- **Jaylen Wright** (RB) — *Solid.* High-value Achane contingency stash.

### AFC North

**Baltimore Ravens** *(Sum +2)* — *Strong rushing environment, but less OL certainty than Buffalo. Flowers is the safest price-adjusted target; Henry requires age-adjusted risk discipline.*
- **Lamar Jackson** (QB) — *Solid.* Elite QB1; health is the central risk.
- **Derrick Henry** (RB) — *Concern.* Still a high-end RB, but age and workload increase downside.
- **Zay Flowers** (WR) — *Solid.* Clear target leader and strongest relative value.
- **Mark Andrews** (TE) — *Concern.* Borderline TE1 rather than a premium option.

**Cincinnati Bengals** *(Sum +1)* — *Division's best passing offense. Chase is the premium asset; Higgins and Brown may offer better relative draft value.*
- **Ja'Marr Chase** (WR) — *Solid.* Elite overall WR1 candidate.
- **Tee Higgins** (WR) — *Solid.* Strong WR2 with weekly WR1 upside.
- **Joe Burrow** (QB) — *Solid.* High-end QB1, though less valuable than mobile QBs in 4-pt passing TDs.
- **Chase Brown** (RB) — *Breakout.* Strong RB1/RB2 candidate if he retains receiving and goal-line roles.
- **Mike Gesicki** (TE) — *Concern.* Late-round TE uncertainty.

**Pittsburgh Steelers** *(Sum +1)* — *Defense and line development support the running game, but this is unlikely to become a high-volume passing offense. Warren is the most attractive cost-adjusted asset.*
- **Aaron Rodgers** (QB) — *Concern.* Low-end QB2; limited rushing and age cap his ceiling.
- **Jaylen Warren** (RB) — *Solid.* Volume-based RB2 candidate, helped by positive game scripts.
- **DK Metcalf** (WR) — *Concern.* Target leader, but weekly volume may be inconsistent.
- **Pat Freiermuth** (TE) — *Solid.* Late TE option after 41-486-4.

**Cleveland Browns** *(Sum -1)* — *Judkins has a credible breakout path through volume, but line and scoring concerns lower his efficiency ceiling. The passing game is a wait-and-see.*
- **Quinshon Judkins** (RB) — *Breakout.* Primary target. 827 yards and seven TDs despite missing three games; cleared for camp.
- **Jerry Jeudy** (WR) — *Concern.* Volume may exist, but efficiency and touchdown opportunity are questionable.
- **David Njoku** (TE) — *Concern.* Potential volume TE, though QB instability lowers his floor.

### AFC South

**Indianapolis Colts** *(Sum +1)* — *Division's best rushing environment. Taylor and Warren are priority assets; Downs is the preferred value receiver.*
- **Jonathan Taylor** (RB) — *Solid.* High-end RB1; elite line and workload, though Indianapolis has discussed reducing his usage.
- **Tyler Warren** (TE) — *Breakout.* Premium TE breakout candidate after exceeding 800 yards as a rookie.
- **Josh Downs** (WR) — *Breakout.* Best likely PPR receiver value following Pittman's departure.
- **Alec Pierce** (WR) — *Concern.* Big-play upside; recovering from ankle surgery.
- **Daniel Jones** (QB) — *Concern.* Streaming QB with rushing value, but Achilles recovery adds volatility.

**Jacksonville Jaguars** *(Sum +1)* — *Good offense, but less concentrated than Houston or Indianapolis. Thomas is the preferred target; Lawrence is valuable only at a modest price.*
- **Trevor Lawrence** (QB) — *Concern.* Low-end QB1 with upside, but not a priority in one-QB.
- **Brian Thomas Jr.** (WR) — *Breakout.* Best fantasy asset; 2025 target competition may create a discount.
- **Travis Hunter** (WR) — *Concern.* High ceiling, but rehabilitation and two-way deployment complicate projections.
- **LeQuint Allen** (RB) — *Solid.* Committee back with passing-down appeal.

**Houston Texans** *(Sum 0)* — *Strong defense and elite WR1, but the line creates fragility. Collins is the priority; Stroud and Montgomery require discounts.*
- **Nico Collins** (WR) — *Solid.* Clear premium asset; high efficiency and target control.
- **C.J. Stroud** (QB) — *Concern.* Bounce-back candidate, but line play keeps him outside the safest QB1 tier.
- **David Montgomery** (RB) — *Concern.* Touchdown-driven RB2 candidate; weak run blocking lowers efficiency.
- **Tank Dell** (WR) — *Concern.* High-upside return, but health and role remain uncertain.
- **Jayden Higgins** (WR) — *Breakout.* Likely primary outside complement if Dell is eased back.

**Tennessee Titans** *(Sum -6)* — *Draft for price and volume rather than efficiency. Spears and Robinson offer the most asymmetric late-round value.*
- **Cam Ward** (QB) — *Concern.* Late QB2 with developmental and rushing upside.
- **Calvin Ridley** (WR) — *Concern.* Discounted WR3 candidate after injury-shortened 2025.
- **Wan'Dale Robinson** (WR) — *Breakout.* PPR volume sleeper if he secures the primary slot role.
- **Tony Pollard** (RB) — *Concern.* Volume-based RB2/3, but line and game-script risks are significant.
- **Tyjae Spears** (RB) — *Breakout.* Potentially the better price-adjusted back due to receiving usage.

### AFC West

**Denver Broncos** *(Sum +5)* — *Strong infrastructure, but the backfield is difficult to price. Waddle offers the cleanest combination of role and upside.*
- **Bo Nix** (QB) — *Solid.* Low-end QB1; rushing protects his floor.
- **Jaylen Waddle** (WR) — *Solid.* Preferred WR target; projected to edge Sutton in targets.
- **Courtland Sutton** (WR) — *Solid.* Stable WR3 with touchdown value.
- **RJ Harvey** (RB) — *Concern.* Committee uncertainty limits value.
- **J.K. Dobbins** (RB) — *Concern.* Committee uncertainty limits value.
- **Evan Engram** (TE) — *Concern.* Low-priority TE in a system that has produced limited TE volume.

**Los Angeles Chargers** *(Sum +3)* — *The division's best breakout-offense candidate. Hampton and Herbert are preferred targets; McConkey is attractive if his 2025 decline suppresses cost.*
- **Justin Herbert** (QB) — *Breakout.* Improved protection and Mike McDaniel's scheme raise the ceiling.
- **Omarion Hampton** (RB) — *Breakout.* Low-end RB1 with receiving ability and three-down upside.
- **Ladd McConkey** (WR) — *Breakout.* Bounce-back WR2 candidate after Keenan Allen's departure.
- **Quentin Johnston** (WR) — *Concern.* Volatile WR4.

**Kansas City Chiefs** *(Sum +1)* — *Rice and Walker are stronger fantasy selections than Mahomes at current positional prices. Mahomes' mobility and Week 1 readiness remain the critical variables.*
- **Patrick Mahomes II** (QB) — *Concern.* Recovery makes him a riskier QB1; reduced rushing should be expected.
- **Kenneth Walker III** (RB) — *Solid.* High-end RB1 candidate with probable workhorse volume.
- **Rashee Rice** (WR) — *Solid.* Clear WR1 when healthy; elite per-route production.
- **Xavier Worthy** (WR) — *Concern.* Post-hype upside, but target competition remains.
- **Travis Kelce** (TE) — *Concern.* Still usable at TE, though no longer an automatic positional advantage.

**Las Vegas Raiders** *(Sum -2)* — *Concentrate on Jeanty and Bowers. The remaining offense lacks enough scoring and target certainty for aggressive investment.*
- **Ashton Jeanty** (RB) — *Breakout.* High-end RB1 upside after commanding 78% of team rushes and 14% of targets as a rookie.
- **Brock Bowers** (TE) — *Solid.* Elite TE and likely team target leader.
- **Fernando Mendoza** (QB) — *Concern.* Developmental QB; Kirk Cousins may open the season.
- **Tre Tucker** (WR) — *Concern.* Cheap but low-ceiling.

### NFC East

**Philadelphia Eagles** *(Sum +4)* — *Strong line and defense make Philadelphia reliable, but the passing offense may remain low volume. Smith is the cleanest price-adjusted target.*
- **Jalen Hurts** (QB) — *Solid.* Elite QB because of rushing touchdowns; new coordinator adds modest scheme risk.
- **Saquon Barkley** (RB) — *Concern.* Mid-range RB1 with bounce-back potential, but age, injuries and Hurts' goal-line role cap the ceiling.
- **DeVonta Smith** (WR) — *Solid.* Clear WR1 after A.J. Brown's departure.
- **Makai Lemon** (WR) — *Breakout.* Rookie upside as the probable No. 2 receiver.
- **Dallas Goedert** (TE) — *Concern.* Touchdown-dependent low-end TE1.

**Dallas Cowboys** *(Sum +1)* — *The division's best passing environment. Lamb is a first-round anchor; Williams and Pickens are strong at cost. Ferguson is vulnerable to overdrafting.*
- **CeeDee Lamb** (WR) — *Solid.* Elite WR1; averaged a 28% target share in healthy 2025 games.
- **George Pickens** (WR) — *Solid.* Strong WR2 with weekly ceiling, but shares volume with Lamb.
- **Dak Prescott** (QB) — *Solid.* High-end pocket-passing QB; less valuable than rushing QBs under 4-pt passing TDs.
- **Javonte Williams** (RB) — *Solid.* RB1/2 candidate after controlling 64% of carries and most goal-line work.
- **Jake Ferguson** (TE) — *Avoid.* Usable TE1, but inefficient. Vulnerable to overdrafting.

**Washington Commanders** *(Sum -2)* — *Daniels and McLaurin are the preferred exposures. Avoid paying heavily for any Washington running back until roles become clearer.*
- **Jayden Daniels** (QB) — *Concern.* Top-five QB ceiling because of rushing; health is the primary risk.
- **Terry McLaurin** (WR) — *Solid.* Target-concentrated WR2 with ~113 projected targets.
- **Chig Okonkwo** (TE) — *Breakout.* Athletic late-round TE with a plausible path to the No. 2 receiving role.

**New York Giants** *(Sum -3)* — *Considerable upside but also the division's greatest health risk. Dart and Likely are the best relative values; Nabers remains the premium asset when medically cleared.*
- **Jaxson Dart** (QB) — *Concern.* Low-end QB1 with substantial rushing upside; concussion exposure elevated.
- **Malik Nabers** (WR) — *Concern.* WR1 talent, but recovery and QB efficiency must be monitored.
- **Cam Skattebo** (RB) — *Concern.* RB2 with workload upside; health and OL quality widen his outcomes.
- **Isaiah Likely** (TE) — *Breakout.* Strong mid-tier TE sleeper with a larger receiving role than he had in Baltimore.

### NFC North

**Detroit Lions** *(Sum +3)* — *The division's best fantasy offense. Gibbs and St. Brown are first-round anchors; Goff and Williams are useful when appropriately discounted.*
- **Jahmyr Gibbs** (RB) — *Breakout.* Overall RB1 candidate. 22.6 PPR PPG over final eight games; Montgomery's departure strengthens the volume case.
- **Amon-Ra St. Brown** (WR) — *Solid.* One of fantasy's safest WR1s after three consecutive overall WR3 finishes.
- **Jared Goff** (QB) — *Solid.* Reliable QB1/2 at home and in favorable matchups; limited rushing lowers his ceiling.
- **Sam LaPorta** (TE) — *Concern.* Strong rebound candidate, pending injury status.
- **Jameson Williams** (WR) — *Concern.* High-ceiling WR3 whose weekly floor depends on target consistency.

**Chicago Bears** *(Sum +1)* — *Strong ascending offense with more target competition than Detroit. Loveland is the preferred price-adjusted asset; Williams offers upside without elite-QB cost.*
- **Caleb Williams** (QB) — *Solid.* Mid-range QB1 with Year-2 growth potential under Ben Johnson. 58.1% completion rate is the main efficiency concern.
- **Colston Loveland** (TE) — *Breakout.* Breakout TE candidate after commanding a 29% target share over his final five games.
- **Rome Odunze** (WR) — *Breakout.* High-upside WR2 if the passing offense consolidates around him.
- **DJ Moore** (WR) — *Concern.* Strong PPR player, but target competition may suppress his ceiling.

**Green Bay Packers** *(Sum +1)* — *Jacobs is the most dependable asset. The passing game is difficult to project because target volume remains dispersed and the defense may be less capable of controlling games.*
- **Josh Jacobs** (RB) — *Solid.* High-volume RB1/2 after 2,882 yards and 30 TDs over two Green Bay seasons.
- **Jordan Love** (QB) — *Solid.* Mid-range QB1 ceiling; inconsistent volume makes him better as value than priority.
- **Tucker Kraft** (TE) — *Concern.* Breakout ability, though PUP status must be monitored.

**Minnesota Vikings** *(Sum 0)* — *Jefferson remains the clear premium asset, but QB uncertainty makes the remaining passing game difficult to price.*
- **Justin Jefferson** (WR) — *Solid.* Elite WR1 regardless of QB; efficiency depends on the McCarthy-Murray competition.
- **Jordan Addison** (WR) — *Concern.* WR3 with spike-week potential, but target ceiling remains limited beside Jefferson.
- **T.J. Hockenson** (TE) — *Concern.* Mid-tier TE if healthy and maintaining a full route role.

### NFC South

**Atlanta Falcons** *(Sum +1)* — *Robinson is the division's best fantasy asset. London is also highly attractive; avoid paying for a definitive answer at QB before the competition is settled.*
- **Bijan Robinson** (RB) — *Breakout.* Overall RB1 candidate because of elite rushing and receiving usage.
- **Drake London** (WR) — *Solid.* High-end WR1/2 with concentrated targets.
- **Tua Tagovailoa** (QB) — *Concern.* Late QB option; durability and the Penix competition create risk.
- **Kyle Pitts** (TE) — *Concern.* Athletic upside remains, but weekly consistency is still unproven.

**Tampa Bay Buccaneers** *(Sum +1)* — *Tampa's offense has rebound potential through improved line health. Irving is the preferred asset; Mayfield is more attractive as value than as an early QB selection.*
- **Bucky Irving** (RB) — *Breakout.* Primary target if he retains lead rushing and receiving usage.
- **Baker Mayfield** (QB) — *Solid.* Viable QB1/2, particularly if defensive decline produces shootouts.
- **Emeka Egbuka** (WR) — *Breakout.* Ascending receiver with WR2 upside.

**Carolina Panthers** *(Sum 0)* — *McMillan is the clear target. The remaining offense depends on whether Young can make a meaningful fourth-year leap.*
- **Tetairoa McMillan** (WR) — *Solid.* Clear WR1 and best Panthers asset; QB efficiency is the main ceiling constraint.
- **Bryce Young** (QB) — *Concern.* QB2 or matchup streamer until he demonstrates greater passing volume and efficiency.

**New Orleans Saints** *(Sum -1)* — *Olave is the cleanest selection. Etienne has useful upside, but the Kamara split makes his price important.*
- **Chris Olave** (WR) — *Solid.* Strong WR2 with WR1 upside if Shough's late-2025 improvement holds.
- **Tyler Shough** (QB) — *Concern.* Late QB2 with some breakout potential; not yet a standard one-QB starter.
- **Travis Etienne** (RB) — *Concern.* Probable lead back, but Alvin Kamara complicates receiving and snap projections.
- **Jordyn Tyson** (WR) — *Breakout.* High-upside rookie receiver whose target share must be monitored.
- **Juwan Johnson** (TE) — *Solid.* Late-round TE option.

### NFC West

**Los Angeles Rams** *(Sum +4)* — *The division's best passing environment. Prioritize Nacua; Williams remains attractive, but Corum prevents projecting a workhorse share.*
- **Puka Nacua** (WR) — *Solid.* Elite WR1 and first-round anchor.
- **Kyren Williams** (RB) — *Concern.* RB2 with RB1 weeks; Blake Corum reduced his workload to 17.4 touches per game.
- **Davante Adams** (WR) — *Concern.* Productive WR2, but age and hamstring history add risk.
- **Matthew Stafford** (QB) — *Concern.* Strong streamer or QB2; his 46 TDs should regress.
- **Blake Corum** (RB) — *Solid.* High-value handcuff with some standalone FLEX potential.

**Seattle Seahawks** *(Sum +4)* — *JSN is the premium asset. Price offers upside, but a projected slow pace and committee risk make him price-sensitive.*
- **Jaxon Smith-Njigba** (WR) — *Solid.* Top-three WR and legitimate overall WR1 candidate.
- **Jadarian Price** (RB) — *Breakout.* Rookie lead-back candidate; early camp reports suggest backfield remains competitive.
- **Sam Darnold** (QB) — *Solid.* QB2; efficient passer without strong rushing value.
- **Rashid Shaheed** (WR) — *Concern.* Best-ball and spike-week option rather than dependable PPR starter.
- **AJ Barner** (TE) — *Concern.* Late TE dart with limited target upside.

**San Francisco 49ers** *(Sum +2)* — *Purdy may be the best price-adjusted asset. McCaffrey still carries league-winning upside, but his risk profile is among the highest of the first-round players.*
- **Christian McCaffrey** (RB) — *Concern.* Elite RB1, but age, 2025 workload and durability create substantial downside.
- **Brock Purdy** (QB) — *Solid.* Strong QB value; QB6 in points per game since 2023.
- **Mike Evans** (WR) — *Concern.* WR2 with touchdown upside, but now 33 with recent injury decline.
- **Ricky Pearsall** (WR) — *Breakout.* Upside WR4 if he earns a larger route share.
- **George Kittle** (TE) — *Concern.* High-risk late TE coming off a torn Achilles.
- **Kaelon Black** (RB) — *Solid.* Priority McCaffrey handcuff.

**Arizona Cardinals** *(Sum -4)* — *McBride is an elite positional advantage. Wilson may be the best relative value, while Love combines high talent with a fragile offensive environment.*
- **Trey McBride** (TE) — *Solid.* Overall TE1 after outscoring the TE2 by more than 100 PPR points.
- **Jeremiyah Love** (RB) — *Concern.* Dynamic rookie projected to lead the backfield, but line and game scripts add risk.
- **Michael Wilson** (WR) — *Breakout.* Strong value after averaging 19.7 points from Weeks 10-18.
- **Marvin Harrison Jr.** (WR) — *Concern.* Post-hype candidate; his first two seasons showed only average efficiency.
- **Jacoby Brissett** (QB) — *Solid.* Streaming QB supported by projected pass volume.
- **Tyler Allgeier** (RB) — *Solid.* Preferred Love handcuff.

---

## How to use at the draft

1. Before the draft, skim the **Top / bottom environments** callout and mentally flag the +5/-5 teams.
2. When a player is on the board, glance at their team's row in the CSV — the `team_ol + team_defense + team_env` sum tells you the environmental floor.
3. Flip to this doc when you want the **why**: is this player's team environment the reason for their price, or a hidden edge?
4. Use the **tag** (Breakout / Solid / Concern / Avoid) as your tiebreaker after VOR and tier-break — the tag is where scout judgment lives.
