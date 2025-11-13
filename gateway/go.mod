module github.com/Deevins/go_dz_2_univer/gateway

go 1.25.2

require github.com/Deevins/go_dz_2_univer/ledger v0.0.0
replace github.com/Deevins/go_dz_2_univer/ledger => ../ledger

require (
	github.com/Deevins/go_dz_2_univer/ledger v0.0.0
	github.com/gorilla/mux v1.8.1
)