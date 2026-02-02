package services

import (
	"context"
	"fmt"
	"main/server/constant"
	"main/server/core/model"
	"strings"
	"time"
)

func (s *Service) handleActivityIntent(
	ctx context.Context,
	userID, receiverID string,
	intent model.ActivityIntent,
) (bool, error) {

	if strings.TrimSpace(intent.Target) == "" {
		return false, nil // ignore activity intent
	}

	switch intent.Type {

	case "log_activity":
		count, _ := s.repository.CountTodayUserActivity(ctx, userID, intent.Target)
		fmt.Println("wow so you already did																																																																																																																																																																																																																																																																																																																																																																						", intent.Target, "?", count)
		if count > 0 {
			s.rt.SendTo(receiverID, []byte(
				fmt.Sprintf("Wow 😄 you already did %s %d times today!", intent.Target, count),
			))
		}

		return false, s.repository.InsertUserActivity(ctx, model.UserActivity{
			UserID:    userID,
			Type:      "habit",
			Target:    intent.Target,
			CreatedAt: time.Now(),
			IsDone:    false,
		})

	case "complete_activity":

		fmt.Println("masuk complete")

		now := time.Now()

		err := s.repository.MarkDoneTodayUserActivity(
			ctx,
			userID,
			intent.Target,
			now,
		)

		if err == constant.ErrAlreadyDone {
			s.rt.SendTo(receiverID, []byte(
				"You already marked this as done today 😄",
			))
			return true, nil
		}

		if err == nil {
			s.rt.SendTo(receiverID, []byte(
				fmt.Sprintf("Nice 💪 %s marked as completed today!", intent.Target),
			))
		}

		return true, err

	case "check_activity":
		fmt.Println("masuk check")

		count, _ := s.repository.CountTodayUserActivity(ctx, userID, intent.Target)

		if count == 0 {
			s.rt.SendTo(receiverID, []byte(
				fmt.Sprintf("Looks like you haven’t done %s today yet 👀", intent.Target),
			))
		} else {
			s.rt.SendTo(receiverID, []byte(
				fmt.Sprintf("Yep! You’ve done %s %d times today 🎉", intent.Target, count),
			))
		}

		return true, nil
	}

	return false, nil
}
