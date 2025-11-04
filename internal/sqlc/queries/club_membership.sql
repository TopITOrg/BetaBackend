-- name: CheckClubMembership :one
SELECT EXISTS(
    SELECT 1 FROM club_join_requests
    WHERE club_id = $1 AND user_id = $2
      AND status = 'accepted'
      AND is_deleted = false
) AS is_member;