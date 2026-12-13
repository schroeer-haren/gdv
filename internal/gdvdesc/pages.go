// SPDX-License-Identifier: MIT

package gdvdesc

// StatementPages is where the pages of the broker statements (release 2005, published once) are.
const StatementPages = "https://www.gdv-online.de/vuvm/vmabrech/rel2005/"

// IndexPage is the page that lists the record types of a release.
const IndexPage = "samenue.html"

// PortfolioPages is where the pages of the portfolio release of a year ("2023") are: one folder per year.
func PortfolioPages(year string) string {
	return "https://www.gdv-online.de/vuvm/bestand/rel" + year + "/"
}
