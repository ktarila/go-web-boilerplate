const whole = new Intl.NumberFormat('en-GB')

/** How many of something, such as 1,250, whatever language the computer is in. */
export const count = (n: number): string => whole.format(n)
