-- One review for each product and author.
CREATE TABLE reviews (
	product_id text NOT NULL,
	author     text NOT NULL,
	stars      int  NOT NULL CHECK (stars BETWEEN 1 AND 5),
	PRIMARY KEY (product_id, author)
);
