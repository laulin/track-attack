package sim

const smokeCapacity = 10

// ShellStock follows the same AP, HE, smoke order as Battle.Round.
type ShellStock [3]int

// A fresh vehicle or an older save has only the total. Keep that total
// when splitting a reduced load, including the last few rounds.
func (u *Unit) ShellStock() ShellStock {
	if u.Shells != (ShellStock{}) || u.Ammo <= 0 {
		return u.Shells
	}
	gun := u.Gun()
	if gun.machineGun() {
		return ShellStock{}
	}
	if gun.HEOnly() && !u.CanFireArea() {
		return ShellStock{highExplosive: u.Ammo}
	}
	screen := min(smokeCapacity, u.Ammo/2)
	remaining := u.Ammo - screen
	ap := 0
	if !gun.HEOnly() {
		ap = (remaining + 1) / 2
	}
	return ShellStock{ap, remaining - ap, screen}
}

func (s ShellStock) valid(total int) bool {
	return s == (ShellStock{}) || s[armourPiercing] >= 0 && s[highExplosive] >= 0 &&
		s[smoke] >= 0 && s[smoke] <= smokeCapacity && s[armourPiercing]+s[highExplosive]+s[smoke] == total
}

func (u *Unit) spendRound(round int) {
	u.Shells = u.ShellStock()
	u.Shells[round]--
	u.Ammo--
}

func (u *Unit) hasCombatRounds() bool {
	return u.Ammo > u.ShellStock()[smoke]
}

func (u *Unit) AreaAmmo(useSmoke bool) int {
	if useSmoke {
		return u.ShellStock()[smoke]
	}
	return u.ShellStock()[highExplosive]
}
