package blackjack

var cardValues = map[string]int{
    "ace":   11,
    "two":   2,
    "three": 3,
    "four":  4,
    "five":  5,
    "six":   6,
    "seven": 7,
    "eight": 8,
    "nine":  9,
    "ten":   10,
    "jack":  10,
    "queen": 10,
    "king":  10,
    "other": 0,
}

func ParseCard(card string) int {
    return cardValues[card]
}

func FirstTurn(card1, card2, dealerCard string) string {
    playerCard1 := ParseCard(card1)
    playerCard2 := ParseCard(card2)
    dealer := ParseCard(dealerCard)

    total := playerCard1 + playerCard2

    switch {
    case hasPairOfAces(playerCard1, playerCard2):
        return "P"
    case total == 21:
        if dealer < 10 {
            return "W"
        }
        return "S"
    case total >= 17:
        return "S"
    case total <= 11:
        return "H"
    case dealer >= 7:
        return "H"
    default:
        return "S"
    }
}

func hasPairOfAces(c1, c2 int) bool {
    return c1 == 11 && c2 == 11
}