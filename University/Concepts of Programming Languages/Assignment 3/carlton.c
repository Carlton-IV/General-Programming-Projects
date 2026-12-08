#include <stdio.h>

int mystery (int* k) {
    *k += 5;
    return 3 * (*k) - 1;
}

int main() {
    int i = 20, j = 20, sum1, sum2;

    sum1 = (i/2) + mystery(&i);
    sum2 = mystery(&j) + (j/2);
   	printf("Sum 1 = %i\nSum 2 = %i", sum1, sum2);
    return 0;
}