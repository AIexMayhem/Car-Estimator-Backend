DELETE FROM favorites a USING favorites b WHERE a.user_id=b.user_id AND a.listing_id=b.listing_id AND a.id>b.id;
CREATE UNIQUE INDEX favorites_pair ON favorites(user_id,listing_id);
CREATE INDEX listings_recent ON listings(posted_at DESC,listing_id);
