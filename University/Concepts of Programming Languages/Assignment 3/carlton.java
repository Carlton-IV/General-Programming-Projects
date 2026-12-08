public class carlton
{
    public static int mystery (int* k) {
        *k += 5;
        return 3 * (*k) - 1;
    }

    public static void main (String[] args) {
        int i = 20, j = 20, sum1, sum2;
        sum1 = (i / 2) + mystery(&i);
        sum2 = mystery(&j) + (j / 2);
    }
}