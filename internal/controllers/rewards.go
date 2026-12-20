package controllers

import (
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/DIMO-Network/shared/pkg/db"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

type RewardsController struct {
	DB db.Store
}

var zeroAddr common.Address

const ethAddrClaimName = "ethereum_address"

func GetTokenEthAddr(c *fiber.Ctx) (common.Address, error) {
	token := c.Locals("user").(*jwt.Token)
	claims := token.Claims.(jwt.MapClaims) // These should never fail.
	ethAddrAny, ok := claims[ethAddrClaimName]
	if !ok {
		return zeroAddr, fiber.NewError(fiber.StatusUnauthorized, fmt.Sprintf("No %s claim in JWT.", ethAddrClaimName))
	}
	ethAddrStr, ok := ethAddrAny.(string) // These might
	if !ok {
		return zeroAddr, fiber.NewError(fiber.StatusUnauthorized, fmt.Sprintf("Claim %s has unexpected type %T.", ethAddrClaimName, ethAddrAny))
	}
	if !common.IsHexAddress(ethAddrStr) {
		return zeroAddr, fiber.NewError(fiber.StatusUnauthorized, fmt.Sprintf("Claim %s is not a valid Ethereum address.", ethAddrClaimName))
	}
	return common.HexToAddress(ethAddrStr), nil
}

// GetUserRewardsHistory godoc
// @Description  A summary of the user's rewards for past weeks.
// @Success      200 {object} controllers.HistoryResponse
// @Security     BearerAuth
// @Router       /user/history [get]
func (r *RewardsController) GetUserRewardsHistory(c *fiber.Ctx) error {
	return c.JSON(HistoryResponse{Weeks: make([]HistoryResponseWeek, 0)})
}

type HistoryResponse struct {
	Weeks []HistoryResponseWeek `json:"weeks"`
}

type HistoryResponseWeek struct {
	// Start is the starting time of the issuance week.
	Start time.Time `json:"start" example:"2022-04-11T05:00:00Z"`
	// End is the starting time of the issuance week after this one.
	End time.Time `json:"end" example:"2022-04-18T05:00:00Z"`
	// Points is the number of points the user earned this week.
	Points int `json:"points" example:"4000"`
	// Tokens is the number of tokens the user earned this week.
	Tokens *big.Int `json:"tokens" example:"4000" swaggertype:"number"`
}
