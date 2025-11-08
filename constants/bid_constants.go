package constants

// Bid error types
const (
	BID_ERROR_ITEM_NOT_FOUND    = "auction item not found"
	BID_ERROR_AUCTION_ENDED     = "auction has ended"
	BID_ERROR_OWN_ITEM         = "cannot bid on own item"
	BID_ERROR_BID_TOO_LOW      = "bid amount too low"
	BID_ERROR_DATABASE         = "database error"
	BID_ERROR_NOT_ENOUGH_MONEY = "BID_ERROR_NOT_ENOUGH_MONEY"
)

// Auction cancellation error types
const (
	AUCTION_ERROR_ALREADY_ENDED = "auction has already ended"
	AUCTION_ERROR_NOT_OWNER    = "not the owner of this auction"
)

// Bid validation messages
const (
	BID_ERROR_MSG_BID_TOO_LOW = "Bid amount %.2f is less than minimum bid amount %.2f"
) 